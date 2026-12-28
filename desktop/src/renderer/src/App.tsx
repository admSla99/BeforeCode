import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { Button } from "@/components/ui/button";
import { on, Service } from "@/lib/api";
import { AppStore } from "@/lib/app";
import { cardsOf, conversation } from "@/lib/conversation";
import { crewPlans, questionLine, type AnyCrewmate } from "@/lib/crew";
import { working } from "@/lib/firstmate";
import { planGroups } from "@/lib/plans";
import { BfcVersion } from "@/views/BfcVersion";
import { CrewPanel } from "@/views/CrewPanel";
import { CrewSheet } from "@/views/CrewSheet";
import { ErrorMessage } from "@/views/ErrorMessage";
import { MessageBox } from "@/views/MessageBox";
import { PlanView } from "@/views/PlanView";
import { RepositoryMenu } from "@/views/RepositoryMenu";
import { Sidebar } from "@/views/Sidebar";
import { Start } from "@/views/Start";
import { Talk } from "@/views/Talk";
import { UpdateBar } from "@/views/UpdateBar";

/** App is the window: the plans at the left, the conversation with the First mate or an open plan beside them. */
export function App() {
  const [app] = useState(() => new AppStore({ service: Service, on, updates: window.updates }));
  const s = useSyncExternalStore(app.subscribe, app.getState);

  const box = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    const stop = app.start();
    const focus = () => app.setFocused(true);
    const blur = () => app.setFocused(false);
    window.addEventListener("focus", focus);
    window.addEventListener("blur", blur);
    return () => {
      stop();
      window.removeEventListener("focus", focus);
      window.removeEventListener("blur", blur);
    };
  }, [app]);

  // The clock ticks every 5 s; the groups change with the day only.
  const day = s.now.toDateString();
  const groups = useMemo(() => planGroups({ work: s.work, plans: s.plans ?? [], inbox: s.inbox }, new Date(day)), [s.work, s.plans, s.inbox, day]);
  const cards = useMemo(() => cardsOf(s.inbox, s.limit), [s.inbox, s.limit]);
  const items = useMemo(() => conversation(s.conversation, s.exchanges), [s.conversation, s.exchanges]);

  const crew = useMemo(() => crewPlans(s.work, s.crew, s.now), [s.work, s.crew, s.now]);
  const questions = useMemo(() => s.questions.map((q) => questionLine(q, s.now)), [s.questions, s.now]);

  // The line of the crewmates is open beside the conversation and folded beside
  // a plan, until the developer folds or opens it there.
  const place = s.current ? "plan" : "talk";
  const [lineOpen, setLineOpen] = useState({ talk: true, plan: false });
  const opener = useRef<HTMLElement | null>(null);
  const openCrewmate = (crewmate: AnyCrewmate) => {
    opener.current = document.activeElement as HTMLElement | null;
    app.openCrewmate(crewmate);
  };
  const closeCrewmate = useCallback(() => {
    app.closeCrewmate();
    if (opener.current?.isConnected) opener.current.focus();
    else box.current?.focus();
  }, [app]);

  const update = <UpdateBar update={s.update} onInstall={app.installUpdate} onRestart={app.restartToUpdate} />;
  const open = (
    <Button variant="default" onClick={() => void app.choose()}>
      Open repository…
    </Button>
  );

  const openPlan = (id: string) => void app.openPlan(id);

  function page() {
    if (s.loading && !s.plans) {
      return (
        <p role="status" className="m-auto text-muted-foreground">
          Loading repository…
        </p>
      );
    }
    if (!s.plans) {
      return (
        <Start title="This repository did not open" action={open}>
          <ErrorMessage message={s.error} className="text-sm" />
          <p className="mt-3">Open a folder that is a clone of a repository with BeforeCode.</p>
        </Start>
      );
    }
    return (
      <>
        {s.error && <ErrorMessage message={s.error} className="m-3 mb-0" />}
        {s.current ? (
          <div className="min-h-0 flex-1">
            <PlanView
              key={s.current.short_id}
              plan={s.current}
              onBack={() => void app.back()}
              openURL={app.openURL}
              onSend={app.send}
              onReply={app.reply}
              claude={{ turn: s.turn, ...app.claude }}
              onAskClaude={app.askClaude}
              onApprove={app.approve}
              onSubmit={app.submit}
              work={s.work?.plans.find((p) => p.short_id === s.current?.short_id)}
              now={s.now}
              notes={Object.fromEntries((s.inbox?.work.paused ?? []).filter((p) => p.short_id === s.current?.short_id).map((p) => [p.task.id, p.note]))}
              onCopy={app.copyText}
            />
          </div>
        ) : (
          <Talk
            items={items}
            cards={cards}
            plans={s.plans.length > 0}
            error={s.logError}
            onOpen={openPlan}
            onAnswer={app.decide.answer}
            onSkip={app.decide.skip}
            onPullRequest={app.openPullRequest}
            onResume={app.resumeCrew}
            now={s.now}
            onDone={() => box.current?.focus()}
          />
        )}
        <CrewPanel plans={crew} questions={questions} limit={s.limit} now={s.now} onResume={app.resumeCrew} onAutoResume={app.setAutoResume} open={lineOpen[place]} onFold={(open) => setLineOpen({ ...lineOpen, [place]: open })} onOpen={openCrewmate} />
        <MessageBox
          box={box}
          working={working(s.exchanges)}
          waiting={s.exchanges.filter((x) => x.status === "queued").length}
          onSend={app.talk}
          onStop={app.stopFirstmate}
          first={!s.current && !items.length && !cards.count}
        />
      </>
    );
  }

  if (!s.repository) {
    return (
      <main className="flex min-h-0 flex-1 flex-col">
        {s.status?.found === false ? (
          <Start title="bfc is missing">
            <BfcVersion status={s.status} />
          </Start>
        ) : (
          s.ready && (
            <Start title="Open a repository to begin" action={open}>
              <p>BeforeCode keeps its plans inside the repository. Open a folder that is a clone of one.</p>
              {s.error && <ErrorMessage message={s.error} className="mt-3 text-sm" />}
            </Start>
          )
        )}
        <div className="mx-auto w-full max-w-sm">{update}</div>
      </main>
    );
  }

  return (
    <div className="flex min-h-0 flex-1">
      <Sidebar
        groups={groups}
        plans={s.plans ?? []}
        cards={cards.count}
        current={s.current?.short_id ?? ""}
        error={s.workError}
        onHome={() => void app.back()}
        onOpen={openPlan}
        top={<RepositoryMenu repository={s.repository} repositories={s.repositories} status={s.status} alone={s.inbox?.work.alone ?? false} lastSync={s.lastSync} now={s.now} onReopen={app.reopen} onChoose={app.choose} onSync={app.refresh} />}
        bottom={update}
      />
      <main className="flex min-w-0 flex-1 flex-col">{page()}</main>
      {s.crewmate && <CrewSheet key={s.crewmate.id} crewmate={s.crewmate} now={s.now} read={app.readCrewLog} onSay={app.steerCrewmate} onStop={app.stopCrewmate} onAllow={app.allowCrewmate} readReports={app.readCrewReports} onEnd={app.endCrewmate} openURL={app.openURL} onClose={closeCrewmate} />}
    </div>
  );
}
