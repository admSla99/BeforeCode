---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:13:07Z
agent: claude-code
task: T-3
done: true
checks:
  - command: go test -count=1 ./internal/shellgate ./internal/docscheck .
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/shellgate	0.361s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.361s
      ?   	github.com/admSla99/BeforeCode	[no test files]
  - command: bash /tmp/m302/sub.sh 'Firstmate|FirstMate|TheCommandsThat|AgentPresets|ShellHook|Skill|Prime|Setting|Config'
    result: passed
    rejects: false
    output: |-
      121 tests of cmd/bfc match Firstmate|FirstMate|TheCommandsThat|AgentPresets|ShellHook|Skill|Prime|Setting|Config
      PASS
      PASS
      PASS
      PASS
  - command: bash /tmp/m302/mut.sh t3.py no-fixed-denials gates-refused acknowledge-passes-with-all no-reading-commands letters-not-words redirect-passes config-adds-nothing all-without-the-table all-means-nothing commands-of-the-checkout added-not-allowed all-not-allowed refusal-hides-the-list skill-says-nothing
    result: failed
    rejects: true
    output: "acknowledge-passes-with-all: DOES NOT BUILD\n# github.com/admSla99/BeforeCode/cmd/bfc [github.com/admSla99/BeforeCode/cmd/bfc.test]\ncmd\\bfc\\hookshell.go:17:2: \"github.com/admSla99/BeforeCode/internal/core\" imported and not used\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc [build failed]\nFAIL\ngates-refused: rejected by TestFirstmateShellPreset TestTheCommandsThatTheConfigAdds TestTheFirstMateReadsWithCommands \nno-fixed-denials: rejected by TestTheCommandsThatTheConfigAdds TestTheFirstMateReadsWithCommands \nno-reading-commands: rejected by TestAgentPresetsCommandLine TestTheCommandsThatTheConfigAdds TestTheFirstMateReadsWithCommands \nconfig-adds-nothing: rejected by TestTheCommandsThatTheConfigAdds \nredirect-passes: rejected by TestTheCommandsThatTheConfigAdds TestTheFirstMateReadsWithCommands \nletters-not-words: rejected by TestTheCommandsThatTheConfigAdds TestTheFirstMateReadsWithCommands \nall-without-the-table: rejected by TestTheCommandsThatTheConfigAdds \ncommands-of-the-checkout: rejected by TestTheCommandsThatTheConfigAdds \nall-means-nothing: rejected by TestTheCommandsThatTheConfigAdds \nall-not-allowed: rejected by TestTheCommandsThatTheConfigAdds \nadded-not-allowed: rejected by TestTheCommandsThatTheConfigAdds \nskill-says-nothing: rejected by TestFirstmateSkillHoldsTheRulesOfADR0044 \nrefusal-hides-the-list: rejected by TestFirstmateRefusalSaysWhatPasses TestTheCommandsThatTheConfigAdds "
  - command: bash /tmp/m302/mut.sh t3.py acknowledge-passes-with-all
    result: passed
    rejects: true
    output: 'acknowledge-passes-with-all: rejected by TestTheCommandsThatTheConfigAdds '
  - command: go test -count=3 ./cmd/bfc -run 'TestFirstmateRefusal|TestFirstmateShell|TestTheFirstMate|TestTheCommandsThat|AgentPresets|TestFirstmateSkill'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t18.891s"
---

The First mate runs what only reads, the commands the config adds, and never a fixed denial

## Changed
- `cmd/bfc/firstmate.go`: `firstmateReads` beside its `bfc` commands and Gates; `firstmateRefusal` matches prefixes word by word and lists them, those of the config too.
- `cmd/bfc/hookshell.go`: `judgeFirstmate`; the config is read only for a line that its own commands do not cover. With `commands: all` the table of ADR 0042 judges the line. The fixed denials hold in every case, except the Gates that ADR 0049 lets it take; `acknowledge` stays refused.
- `cmd/bfc/roles.go`: the session is allowed what `commands` adds.
- The `firstmate` skill says when to run a command and to cut its output.

## Acceptance criteria
- AC-3: the reading commands are the only change of `AllowedTools`, `TestAgentPresetsCommandLine`.
- AC-12: covered, `TestTheFirstMateReadsWithCommands`, `TestTheCommandsThatTheConfigAdds`; the key for another role is an error, `TestTheRolesSectionRefusesWhatIsWrong`.

## Tests
The tests of the First mate, the shell hook, the skills and prime pass; 14 broken copies are each rejected.

## Left
none

## Questions
none
