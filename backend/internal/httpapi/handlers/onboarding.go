package handlers

import (
	"net/http"
	"sort"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

func (h *Handlers) onboardingProgress(r *http.Request) ([]dto.OnboardingProgress, error) {
	rows, err := h.q.ListAllOnboardingTasks(r.Context())
	if err != nil {
		return nil, err
	}
	type agg struct {
		name, title string
		done, total int
	}
	byEmp := map[string]*agg{}
	order := []string{}
	for _, row := range rows {
		id := row.OnboardingTask.EmployeeID.String()
		a, ok := byEmp[id]
		if !ok {
			a = &agg{name: row.EmployeeName, title: row.EmployeeTitle}
			byEmp[id] = a
			order = append(order, id)
		}
		a.total++
		if row.OnboardingTask.Done {
			a.done++
		}
	}
	out := make([]dto.OnboardingProgress, 0, len(order))
	for _, id := range order {
		a := byEmp[id]
		pct := 0
		if a.total > 0 {
			pct = int(float64(a.done) / float64(a.total) * 100)
		}
		out = append(out, dto.OnboardingProgress{EmployeeID: id, Name: a.name, Title: a.title, Done: a.done, Total: a.total, Pct: pct})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pct > out[j].Pct })
	return out, nil
}

func (h *Handlers) NewHires(w http.ResponseWriter, r *http.Request) {
	out, err := h.onboardingProgress(r)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load onboarding")
		return
	}
	httpapi.JSON(w, http.StatusOK, out)
}

func (h *Handlers) TasksFor(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	if caller.Role != "admin" && caller.EmployeeID != id.String() {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	tasks, err := h.q.ListOnboardingTasksByEmployee(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load tasks")
		return
	}
	out := make([]dto.OnboardingTask, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, dto.FromOnboardingTask(t))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

func (h *Handlers) ToggleTask(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	task, err := h.q.GetOnboardingTask(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	if caller.Role != "admin" && task.EmployeeID.String() != caller.EmployeeID {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	updated, err := h.q.ToggleOnboardingTask(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not update task")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromOnboardingTask(updated))
}
