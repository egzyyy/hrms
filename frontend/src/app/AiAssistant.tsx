import { useEffect, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Send, MessagesSquare, Sparkles, X } from "lucide-react";
import { api } from "@/lib/api";

// One line in the conversation thread.
type ChatMessage = { id: number; role: "user" | "ai"; text: string; error?: boolean };

// A couple of one-tap example questions shown before the first message.
const SUGGESTIONS = [
  "How many annual leave days do I have left?",
  "What is the company sick leave policy?",
];

/**
 * AiAssistant is a floating chat widget: a round launcher button pinned to the
 * bottom-right of the viewport (stays put while the page scrolls) that opens a
 * chat panel and closes back to the button. It talks to the backend's
 * POST /api/ai/ask endpoint; each question is answered independently by Claude
 * (with function-calling tools over the HR database).
 */
export function AiAssistant() {
  const [open, setOpen] = useState(false);
  const [input, setInput] = useState("");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const nextId = useRef(1);
  const bottomRef = useRef<HTMLDivElement>(null);

  // Keep the newest message in view whenever the thread grows or the panel opens.
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages, open]);

  const ask = useMutation({
    mutationFn: (q: string) => api.ai.ask(q),
    onSuccess: (res) =>
      setMessages((m) => [...m, { id: nextId.current++, role: "ai", text: res.answer }]),
    onError: (err) =>
      setMessages((m) => [
        ...m,
        { id: nextId.current++, role: "ai", text: (err as Error).message, error: true },
      ]),
  });

  const submit = (q: string) => {
    const trimmed = q.trim();
    if (!trimmed || ask.isPending) return;
    setMessages((m) => [...m, { id: nextId.current++, role: "user", text: trimmed }]);
    setInput("");
    ask.mutate(trimmed);
  };

  return (
    <>
      {/* Chat panel — only mounted while open */}
      {open && (
        <div className="fixed bottom-24 right-6 z-50 flex w-[360px] max-w-[calc(100vw-3rem)] flex-col overflow-hidden rounded-card border border-border bg-surface shadow-xl">
          {/* Header */}
          <div className="flex items-center justify-between bg-primary px-4 py-3 text-white">
            <div className="flex items-center gap-2">
              <MessagesSquare size={20} />
              <span className="font-semibold">HR AI Assistant</span>
            </div>
            <button
              type="button"
              onClick={() => setOpen(false)}
              aria-label="Close assistant"
              className="rounded-full p-1 hover:bg-white/20"
            >
              <X size={18} />
            </button>
          </div>

          {/* Conversation thread */}
          <div className="flex h-80 flex-col gap-3 overflow-y-auto bg-background p-4">
            {messages.length === 0 && !ask.isPending && (
              <div className="m-auto max-w-xs text-center">
                <Sparkles size={28} className="mx-auto mb-2 text-primary" />
                <p className="text-sm text-text-secondary">
                  Ask me about your leave, company policies, and more.
                </p>
              </div>
            )}

            {messages.map((m) =>
              m.role === "user" ? (
                <div key={m.id} className="flex justify-end">
                  <div className="max-w-[80%] whitespace-pre-wrap rounded-2xl rounded-br-sm bg-primary px-4 py-2 text-sm text-white">
                    {m.text}
                  </div>
                </div>
              ) : (
                <div key={m.id} className="flex items-end gap-2">
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary text-white">
                    <Sparkles size={16} />
                  </div>
                  <div
                    className={`max-w-[80%] whitespace-pre-wrap rounded-2xl rounded-bl-sm px-4 py-2 text-sm ${
                      m.error ? "bg-danger-bg text-danger" : "border border-border bg-surface"
                    }`}
                  >
                    {m.text}
                  </div>
                </div>
              ),
            )}

            {/* Typing indicator while waiting for the answer */}
            {ask.isPending && (
              <div className="flex items-end gap-2">
                <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary text-white">
                  <Sparkles size={16} />
                </div>
                <div className="flex gap-1 rounded-2xl rounded-bl-sm border border-border bg-surface px-4 py-3">
                  <span className="h-2 w-2 animate-bounce rounded-full bg-text-secondary [animation-delay:-0.3s]" />
                  <span className="h-2 w-2 animate-bounce rounded-full bg-text-secondary [animation-delay:-0.15s]" />
                  <span className="h-2 w-2 animate-bounce rounded-full bg-text-secondary" />
                </div>
              </div>
            )}

            <div ref={bottomRef} />
          </div>

          {/* Suggestions (only before the first message) */}
          {messages.length === 0 && (
            <div className="flex flex-wrap gap-2 border-t border-border px-3 pt-3">
              {SUGGESTIONS.map((s) => (
                <button
                  key={s}
                  type="button"
                  onClick={() => submit(s)}
                  className="rounded-full border border-border px-3 py-1 text-xs text-text-secondary hover:bg-background"
                >
                  {s}
                </button>
              ))}
            </div>
          )}

          {/* Input bar */}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              submit(input);
            }}
            className="flex items-center gap-2 p-3"
          >
            <input
              value={input}
              onChange={(e) => setInput(e.target.value)}
              placeholder="Type a message…"
              className="h-10 flex-1 rounded-full border border-border px-4 text-sm outline-none focus:border-primary"
            />
            <button
              type="submit"
              disabled={ask.isPending || !input.trim()}
              aria-label="Send"
              className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-primary text-white hover:bg-primary-hover disabled:opacity-50"
            >
              <Send size={18} />
            </button>
          </form>
        </div>
      )}

      {/* Launcher button — always visible, pinned to the viewport */}
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-label={open ? "Close assistant" : "Open assistant"}
        className="fixed bottom-6 right-6 z-50 flex h-14 w-14 items-center justify-center rounded-full bg-primary text-white shadow-lg transition hover:bg-primary-hover"
      >
        {open ? <X size={24} /> : <MessagesSquare size={24} />}
      </button>
    </>
  );
}
