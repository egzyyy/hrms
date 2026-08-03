// This file implements the AI assistant: a single endpoint that answers
// natural-language questions about HR data. It uses Claude with "function
// calling" — the model is given a set of tools that map to the same database
// queries the rest of the API uses, decides which to call, and we run them and
// feed the results back until it produces an answer. The model never touches the
// database directly; every tool enforces the caller's access just like the
// normal REST handlers do.
package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/toolrunner"
	"github.com/google/uuid"

	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

// aiNoInput is the input type for tools that take no arguments. The tool runner
// generates a JSON schema from this struct; an empty struct yields an empty
// object schema, which is what we want for "just fetch and return" tools.
type aiNoInput struct{}

// AIAsk handles POST /api/ai/ask. Body: {"question": "..."}. Response:
// {"answer": "..."}. Requires a valid login token (wired in the router) and a
// configured Claude API key; without the key the endpoint reports 503 so the
// rest of the app keeps working.
func (h *Handlers) AIAsk(w http.ResponseWriter, r *http.Request) {
	if h.anthropicKey == "" {
		httpapi.Error(w, http.StatusServiceUnavailable, "AI assistant is not configured")
		return
	}
	caller, ok := httpapi.CallerFrom(r.Context())
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	var in struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(in.Question) == "" {
		httpapi.Error(w, http.StatusBadRequest, "question is required")
		return
	}

	ctx := r.Context()
	client := anthropic.NewClient(option.WithAPIKey(h.anthropicKey))

	// A short system prompt keeps the model grounded: answer only from the tools,
	// never invent HR data, and stay concise.
	system := "You are the assistant for an internal HR management system (HRMS). " +
		"Answer the user's question using ONLY the tools provided; never invent employees, " +
		"balances, or numbers. If no tool can answer the question, say so plainly. " +
		"Keep answers short and factual. Today's date is " + h.today().Format("2006-01-02") +
		". The current user's role is " + caller.Role + "."

	runner := client.Beta.Messages.NewToolRunner(
		h.aiTools(caller, empID),
		anthropic.BetaToolRunnerParams{
			BetaMessageNewParams: anthropic.BetaMessageNewParams{
				Model:     anthropic.ModelClaudeOpus4_8,
				MaxTokens: 4096,
				System:    []anthropic.BetaTextBlockParam{{Text: system}},
				Messages: []anthropic.BetaMessageParam{
					anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(in.Question)),
				},
			},
			// Cap the tool-call loop so a confused model can't run forever.
			MaxIterations: 6,
		},
	)

	msg, err := runner.RunToCompletion(ctx)
	if err != nil {
		// Log the real error (bad key, no credit, etc.) for the operator; the
		// client only gets a generic message so we don't leak internals.
		log.Printf("ai/ask: claude request failed: %v", err)
		httpapi.Error(w, http.StatusBadGateway, "AI request failed")
		return
	}

	// Concatenate the text blocks of the final assistant message into one answer.
	var b strings.Builder
	for _, block := range msg.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			b.WriteString(t.Text)
		}
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"answer": strings.TrimSpace(b.String())})
}

// aiTools builds the tool set for one request. The closures capture the caller
// and their employee id, so each tool acts strictly within that user's access —
// self-scoped data for everyone, org-wide data only for admins.
func (h *Handlers) aiTools(caller httpapi.Caller, empID uuid.UUID) []anthropic.BetaTool {
	var tools []anthropic.BetaTool

	// The caller's own remaining leave balances.
	if t, err := toolrunner.NewBetaToolFromJSONSchema(
		"get_my_leave_balances",
		"Get the current user's leave balances for each leave type (annual, sick, unpaid), "+
			"including entitlement, days used, and days remaining.",
		func(ctx context.Context, _ aiNoInput) (anthropic.BetaToolResultBlockParamContentUnion, error) {
			rows, err := h.q.MyLeaveBalances(ctx, empID)
			if err != nil {
				return aiText("Error: could not load leave balances."), nil
			}
			return aiJSON(toSelfBalances(rows)), nil
		},
	); err == nil {
		tools = append(tools, t)
	}

	// Company leave policy (entitlement per type). Readable by anyone.
	if t, err := toolrunner.NewBetaToolFromJSONSchema(
		"get_leave_policies",
		"Get the company leave policy: the number of days per year allotted for each leave type.",
		func(ctx context.Context, _ aiNoInput) (anthropic.BetaToolResultBlockParamContentUnion, error) {
			rows, err := h.q.ListLeavePolicies(ctx)
			if err != nil {
				return aiText("Error: could not load leave policies."), nil
			}
			out := make([]dto.LeavePolicy, 0, len(rows))
			for _, p := range rows {
				out = append(out, dto.LeavePolicy{Type: p.Type, Entitlement: p.Entitlement})
			}
			return aiJSON(out), nil
		},
	); err == nil {
		tools = append(tools, t)
	}

	// Employee directory — admin only. Returns names, departments, titles, and
	// status; deliberately excludes salaries and other sensitive fields.
	if t, err := toolrunner.NewBetaToolFromJSONSchema(
		"list_employees",
		"List all employees with their department, job title, and status. Only available to admins.",
		func(ctx context.Context, _ aiNoInput) (anthropic.BetaToolResultBlockParamContentUnion, error) {
			if caller.Role != "admin" {
				return aiText("Error: only administrators can list all employees."), nil
			}
			rows, err := h.q.ListEmployees(ctx)
			if err != nil {
				return aiText("Error: could not list employees."), nil
			}
			type emp struct {
				Name       string `json:"name"`
				Department string `json:"department"`
				Title      string `json:"title"`
				Status     string `json:"status"`
			}
			out := make([]emp, 0, len(rows))
			for _, e := range rows {
				out = append(out, emp{Name: e.Name, Department: e.Department, Title: e.Title, Status: e.Status})
			}
			return aiJSON(out), nil
		},
	); err == nil {
		tools = append(tools, t)
	}

	return tools
}

// aiText wraps a plain string as a tool result. Used for error messages the
// model can relay to the user.
func aiText(s string) anthropic.BetaToolResultBlockParamContentUnion {
	return anthropic.BetaToolResultBlockParamContentUnion{OfText: &anthropic.BetaTextBlockParam{Text: s}}
}

// aiJSON serializes v to JSON and returns it as a tool result, so the model sees
// structured data it can summarize.
func aiJSON(v any) anthropic.BetaToolResultBlockParamContentUnion {
	b, err := json.Marshal(v)
	if err != nil {
		return aiText("Error: could not serialize result.")
	}
	return aiText(string(b))
}
