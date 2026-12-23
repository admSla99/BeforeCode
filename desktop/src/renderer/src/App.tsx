import { useEffect, useState, useSyncExternalStore } from "react";
import { Button } from "@/components/ui/button";
import { on, Service } from "@/lib/api";
import { AppStore, narrow, type Tab } from "@/lib/app";
import { syncText } from "@/lib/sync";
import { cn } from "@/lib/utils";
import { BfcVersion } from "@/views/BfcVersion";
import { Conversation } from "@/views/Conversation";
import { ErrorMessage } from "@/views/ErrorMessage";
import { Inbox } from "@/views/Inbox";
import { PlanList } from "@/views/PlanList";
import { PlanView } from "@/views/PlanView";
import { TasksPane } from "@/views/TasksPane";
import { UpdateBar } from "@/views/UpdateBar";

const tabs: { id: Tab; title: string }[] = [
  { id: "inbox", title: "Inbox" },
  { id: "plans", title: "Plans" },
  { id: "conversation", title: "Conversation" },
];

/** App is the window: a list or an open plan, and the Tasks pane beside it. */
export function App() {
  const [app] = useState(() => new AppStore({ service: Service, on, updates: window.updates }, window.innerWidth));
  const s = useSyncExternalStore(app.subscribe, app.getState);

  useEffect(() => {
    const stop = app.start();
    const listeners: [string, (e: Event) => void][] = [
      ["focus", () => app.setFocused(true)],
      ["blur", () => app.setFocused(false)],
      ["resize", () => app.setWidth(window.innerWidth)],
      ["keydown", (e) => (e as KeyboardEvent).key === "Escape" && app.closeOver()],
    ];
    for (const [name, listener] of listeners) window.addEventListener(name, listener);
    return () => {
      stop();
      for (const [name, listener] of listeners) window.removeEventListener(name, listener);
    };
  }, [app]);

  const openPlan = (id: string) => void app.openPlan(id);
  const syncStatus = syncText(s.lastSync, s.now);

  function main() {
    if (s.error) return <ErrorMessage message={s.error} />;
    if (s.loading) return <p className="text-muted-foreground">Loading repository…</p>;
    if (!s.plans) return s.status?.found && <p className="text-muted-foreground">Open a clone of a repository to see its plans.</p>;
    if (s.tab === "inbox" && s.inbox) {
      return <Inbox inbox={s.inbox} onOpen={openPlan} firstmate={{ exchanges: s.exchanges, ...app.firstmate }} decide={{ submitted: s.submitted, ...app.decide }} />;
    }
    if (s.tab === "conversation") return <Conversation turns={s.conversation} />;
    return <PlanList plans={s.plans} onOpen={openPlan} />;
  }

  return (
    <>
      <UpdateBar update={s.update} onInstall={app.installUpdate} onRestart={app.restartToUpdate} />
      <div className="relative flex min-h-0 flex-1">
        <div className="flex min-w-0 flex-1 flex-col overflow-y-auto">
          {s.current ? (
            <PlanView
              key={s.current.short_id}
              plan={s.current}
              onBack={() => void app.back()}
              backLabel={s.tab === "inbox" ? "Inbox" : "Plans"}
              openURL={app.openURL}
              onSend={app.send}
              onReply={app.reply}
              syncStatus={syncStatus}
              onRefresh={() => app.refresh()}
              claude={{ turn: s.turn, ...app.claude }}
              onAskClaude={app.askClaude}
              onApprove={app.approve}
              onSubmit={app.submit}
            />
          ) : (
            <>
              <header className="flex items-center gap-4 border-b bg-card px-5 py-2.5">
                <h1 className="text-base font-bold">BeforeCode</h1>
                <BfcVersion status={s.status} />
                {s.repository && (
                  <nav className="flex gap-1" aria-label="Repository views">
                    {tabs.map(({ id, title }) => (
                      <Button
                        key={id}
                        variant="ghost"
                        className={cn("rounded-none border-b-2 border-transparent", s.tab === id && "border-primary text-primary")}
                        aria-current={s.tab === id ? "page" : undefined}
                        onClick={() => void app.show(id)}
                      >
                        {title}
                      </Button>
                    ))}
                  </nav>
                )}
                <span className="flex-1" />
                {s.repository && (
                  <>
                    <span className="text-muted-foreground" role="status">
                      {syncStatus}
                    </span>
                    <Button aria-label="Sync now" onClick={() => app.refresh()}>
                      ⟳
                    </Button>
                  </>
                )}
                <Button variant="default" disabled={!s.status?.found} onClick={() => void app.choose()}>
                  Open repository…
                </Button>
              </header>
              <main className="px-5 py-4">
                {s.repository && <p className="mono mb-3 text-muted-foreground">{s.repository}</p>}
                {main()}
              </main>
            </>
          )}
        </div>
        {s.repository && (
          <TasksPane
            work={s.work}
            error={s.openError || s.workError}
            now={s.now}
            open={narrow(s) ? s.paneOver : s.paneOpen}
            over={narrow(s)}
            onOpen={openPlan}
            onShow={() => app.showPane(true)}
            onHide={() => app.showPane(false)}
            onCopy={app.copyText}
          />
        )}
      </div>
    </>
  );
}
