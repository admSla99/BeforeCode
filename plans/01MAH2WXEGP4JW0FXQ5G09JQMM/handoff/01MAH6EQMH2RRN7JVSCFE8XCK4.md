---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:16:53Z
agent: claude-code
task: T-4
done: true
checks:
  - command: bash /tmp/m302/sub.sh 'Skill|Doctor|Setting|Roles|Config|AgentPresets|PrimeFirst|EverySession'
    result: passed
    rejects: false
    output: |-
      82 tests of cmd/bfc match Skill|Doctor|Setting|Roles|Config|AgentPresets|PrimeFirst|EverySession
      PASS
      PASS
      PASS
      PASS
  - command: go test -count=1 ./internal/doctor ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.323s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.226s
  - command: bash /tmp/m302/mut.sh t4.py no-list only-claude-skills lists-beforecode lists-those-for-people both-copies ignores-the-names off-still-lists all-without-the-tool all-not-allowed review-reads-skills heading-without-skills strict-yaml-only doctor-hides-the-missing doctor-hides-the-broken doctor-hides-the-skills skill-teaches-nothing
    result: failed
    rejects: true
    output: "only-claude-skills: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestThePromptListsTheSkillsOfTheRepository TestTheSkillsSetting \nlists-those-for-people: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestThePromptListsTheSkillsOfTheRepository TestTheSkillsSetting \nlists-beforecode: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestThePromptListsTheSkillsOfTheRepository TestTheSkillsSetting \nno-list: rejected by TestThePromptListsTheSkillsOfTheRepository TestTheSkillsSetting \noff-still-lists: DOES NOT BUILD\n# github.com/admSla99/BeforeCode/cmd/bfc [github.com/admSla99/BeforeCode/cmd/bfc.test]\ncmd\\bfc\\roleskills.go:13:2: \"github.com/admSla99/BeforeCode/internal/config\" imported and not used\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc [build failed]\nFAIL\nignores-the-names: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestTheSkillsSetting \nall-without-the-tool: rejected by TestTheSkillsSetting \nboth-copies: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestThePromptListsTheSkillsOfTheRepository TestTheSkillsSetting \nheading-without-skills: rejected by TestTheSkillsSetting \nall-not-allowed: rejected by TestTheSkillsSetting \nreview-reads-skills: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestTheSkillsSetting \nstrict-yaml-only: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestReadSkillHead TestThePromptListsTheSkillsOfTheRepository TestTheSkillsSetting \nskill-teaches-nothing: rejected by TestFirstmateSkillHoldsTheRulesOfADR0044 \ndoctor-hides-the-skills: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong \ndoctor-hides-the-broken: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong \ndoctor-hides-the-missing: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong "
  - command: go test -count=3 ./cmd/bfc -run 'TestThePromptLists|TestTheSkillsSetting|TestDoctorNames|TestReadSkillHead|TestFirstmateSkill|TestDoctorWarnsAboutAMissing'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t10.267s"
  - command: bash /tmp/m302/mut.sh t4.py off-still-lists
    result: passed
    rejects: true
    output: 'off-still-lists: rejected by TestDoctorNamesTheSkillsAndWhatIsWrong TestTheSkillsSetting '
---

The prompt of a role ends with the skills of the repository, or its session gets the Skill tool, or none

## Changed
- `cmd/bfc/roleskills.go`: reads `.claude/skills` and `.agents/skills` of the directory a session works in; without `beforecode`, those with `disable-model-invocation` and those without a name or a description. A description with a colon and no quotes, which is no YAML, is read all the same.
- `cmd/bfc/roles.go`: `equip` ends the prompt with the list (`project` or names), or offers and allows Skill (`all`).
- `bfc doctor`: the check `roles` names the skills of each role and warns about a missing or broken one.
- The `firstmate` skill says how to learn a procedure: a plan whose Task adds `.agents/skills/<name>/SKILL.md`.

## Acceptance criteria
- AC-8: covered, `TestThePromptListsTheSkillsOfTheRepository`, `TestTheSkillsSetting`.
- AC-9: covered, `TestTheSkillsSetting`.
- AC-10: covered, `TestDoctorNamesTheSkillsAndWhatIsWrong`, `TestDoctorWarnsAboutAMissingServer`.
- AC-11: the real run comes with T-5.

## Tests
The tests of skills, doctor, settings and presets pass; 16 broken copies are each rejected.

## Left
none

## Questions
none
