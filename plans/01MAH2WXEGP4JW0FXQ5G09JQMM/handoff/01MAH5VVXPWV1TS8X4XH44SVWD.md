---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:06:34Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go test -count=1 ./internal/agent/... ./internal/config ./internal/doctor ./internal/shellgate
    result: passed
    rejects: false
    output: |-
      ?   	github.com/admSla99/BeforeCode/internal/agent	[no test files]
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	2.290s
      ok  	github.com/admSla99/BeforeCode/internal/config	0.395s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.845s
      ok  	github.com/admSla99/BeforeCode/internal/shellgate	0.259s
  - command: bash /tmp/m302/sub.sh 'Roles|Role|Setting|Config|Layer|AgentPresets|Doctor|Unknown|ShellHook|EverySession|TestInit|Migrate|Setup|ImplementPrepare'
    result: passed
    rejects: false
    output: |-
      105 tests of cmd/bfc match Roles|Role|Setting|Config|Layer|AgentPresets|Doctor|Unknown|ShellHook|EverySession|TestInit|Migrate|Setup|ImplementPrepare
      PASS
      PASS
      PASS
      PASS
  - command: bash /tmp/m302/mut.sh t2.py team-from-the-checkout personal-per-worktree team-over-personal personal-for-every-role team-role-in-personal-file added-tool-not-allowed every-server server-not-allowed mcp-flag-lost set-in-an-agent show-hides-the-layer doctor-silent doctor-skips-the-checkout writing-tool-for-all section-in-version-11 render-drops-roles set-forgets-the-rest writes-version-11
    result: failed
    rejects: true
    output: "team-over-personal: rejected by TestTheLayersOfARole \npersonal-for-every-role: rejected by TestAPersonalSectionForATeamRole TestTheLayersOfARole \nteam-from-the-checkout: rejected by TestWhereASettingCounts \npersonal-per-worktree: rejected by TestWhereASettingCounts \nteam-role-in-personal-file: rejected by TestSetAndUnsetAPersonalSetting TestTheRolesSectionRefusesWhatIsWrong \nevery-server: rejected by TestTheTeamsSettingsReachTheSession \nadded-tool-not-allowed: rejected by TestTheTeamsSettingsReachTheSession \nserver-not-allowed: rejected by TestAPersonalSectionForATeamRole TestTheTeamsSettingsReachTheSession \nmcp-flag-lost: rejected by TestACommandLineHasTheMCPServersOfTheTask \nshow-hides-the-layer: rejected by TestConfigShowsEveryRoleWithTheLayerOfEachValue \nset-in-an-agent: rejected by TestConfigSetRefuses \ndoctor-silent: rejected by TestDoctorWarnsAboutAMissingServer \nwriting-tool-for-all: rejected by TestTheRolesSectionRefusesWhatIsWrong \nrender-drops-roles: rejected by TestTheRolesSection \nsection-in-version-11: rejected by TestTheRolesSectionRefusesWhatIsWrong \ndoctor-skips-the-checkout: DOES NOT BUILD\n# github.com/admSla99/BeforeCode/cmd/bfc [github.com/admSla99/BeforeCode/cmd/bfc.test]\ncmd\\bfc\\roles.go:289:5: declared and not used: cfg\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc [build failed]\nFAIL\nset-forgets-the-rest: rejected by TestSetAndUnsetAPersonalSetting \nwrites-version-11: rejected by TestParseReadsSelfApprovalInVersionFour TestRenderWritesTheCurrentVersion "
  - command: bash /tmp/m302/mut.sh t2.py doctor-skips-the-checkout
    result: passed
    rejects: true
    output: 'doctor-skips-the-checkout: rejected by TestDoctorWarnsAboutAMissingServer '
  - command: go test -count=3 ./internal/config ./internal/agent/claude ./cmd/bfc -run 'Roles|Personal|Render|ParseRe|MCP|TestTheTeams|TestTheLayers|TestWhereA|TestAPersonal|TestConfig|MissingServer|AgentPresets|UnknownRole|TestInitCreates'
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/config	0.393s
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	1.604s
      ok  	github.com/admSla99/BeforeCode/cmd/bfc	15.107s
---

The settings of the roles: config version 12 with roles, the personal file, three layers, bfc config

## Changed
- `internal/config`: version 12 with the section `roles` (`effort`, `skills`, `tools`, `mcp`, `commands`), `ParsePersonal`, `SetPersonal`, `UnsetPersonal`.
- `cmd/bfc/roles.go`: the layers built in, team, personal; `sessions.start` gives every session the settings of its role as they are at that moment. The team's section and `.mcp.json` are read from the default branch's committed copy with the same code as `gate.allow` (`cmd/bfc/defaultbranch.go`, moved out of `hookshell.go`).
- `cmd/bfc/config.go`: `bfc config [--json]`, `set`, `unset`. `bfc doctor` has the check `roles`.
- `skills` and `commands` are read, checked and shown; they take effect with T-3 and T-4.
- Beside Edit, Write, NotebookEdit (and MultiEdit), `tools` refuses PowerShell, Monitor and, for `doctor`, Bash: their commands run beside the shell gate. `Skill` is `skills: all`.

## Acceptance criteria
- AC-7: covered, `TestTheRolesSection`, `TestTheRolesSectionRefusesWhatIsWrong`, `TestTheTeamsSettingsReachTheSession`.
- AC-10: the server half, `TestDoctorWarnsAboutAMissingServer`; the skills come with T-4.
- AC-15: covered, `TestTheLayersOfARole`, `TestAPersonalSectionForATeamRole`.
- AC-16: covered, `TestWhereASettingCounts`.
- AC-17: covered, `TestConfigShowsEveryRoleWithTheLayerOfEachValue`, `TestConfigSetRefuses`, `TestSetAndUnsetAPersonalSetting`.

## Tests
The tests of the changed packages and of config, roles, doctor, init and the shell hook in `cmd/bfc` pass; 18 broken copies are each rejected by a new test.

## Left
none

## Questions
none
