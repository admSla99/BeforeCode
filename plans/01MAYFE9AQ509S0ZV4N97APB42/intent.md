---
title: "Runner: watch CI of its pull request and fix failures by itself"
labels: [autonomy]
---

## The ask

"takyto pristup sa mi vsak nepaci. pre mna ako pouzivatela ma byt takato oprava CI bud uplne autoamtcika cize ty si mal sam rozhodnut ako to opravit ked si dostal od crewmate report ze failuje CI a spustit noveho crewmate ktory by to opravil. Preco to tak nefunguje. Ako referenciu sa mozes pozriet do zdrojoevho kodu infinitarty. na ceste D:\Projects\infinitary-apps ako sa to riesi tam a navrhni riesenie takychto situacii"

"ano ten navrh je fajn. vytvor plan"

## Problem

The runner ends after it opens the pull request, and nobody watches its CI. A failed check waits until the developer notices it, and a done Crewmate cannot be opened again, so the developer fixes it by hand in another session.

## The agreed proposal

1. After the pull request the runner watches its checks (`gh pr checks`) until they finish, without a model.
2. On a failure it starts a fix session by itself on the plan branch with the log of the failed check, pushes and watches again. No new Task and no new approval while scope and acceptance criteria do not change.
3. After 3 failed tries, or when a fix would need a weakened test or a changed scope, the plan is Blocked in the Inbox and the developer decides.
4. The merge stays with the developer.

It changes ADR 0037: the runner writes only the pull request to GitHub today. Watching CI must not block other plans (see `bfc-ayas`).

## Reference

Infinitary reads the checks without a model and wakes the Crewmate on the first failure and at the end (`D:\Projects\infinitary-apps\src\core\orchestrator\checkWatch.ts`).

## How we know it worked

- A pull request of the runner whose check fails gets a fix pushed to its branch with no action of the developer.
- After 3 failed tries the plan is in the Inbox as Blocked.
