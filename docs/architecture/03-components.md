<!-- `fitness architecture-components --fix` writes this view from the code; edit only its people, external systems, their arrows and their rows. -->

# Components

```mermaid
C4Component
    title Check programs

    Person(developer, "1 Developer")
    Container_Boundary(checks, "Check programs") {
        Component(check_programs, "2 Check programs", "Go", "cmd/fitness-check-*")
        Component(internal_agents, "3 internal/agents", "Go", "internal/agents")
        Component(internal_architecture, "4 internal/architecture", "Go", "internal/architecture")
        Component(internal_clonedetect, "5 internal/clonedetect", "Go", "internal/clonedetect")
        Component(internal_config, "6 internal/config", "Go", "internal/config")
        Component(internal_describe, "7 internal/describe", "Go", "internal/describe")
        Component(internal_diagrams, "8 internal/diagrams", "Go", "internal/diagrams")
        Component(internal_findings, "9 internal/findings", "Go", "internal/findings")
        Component(internal_git, "10 internal/git", "Go", "internal/git")
        Component(internal_lang, "11 internal/lang", "Go", "internal/lang")
        Component(internal_match, "12 internal/match", "Go", "internal/match")
        Component(internal_mdfilename, "13 internal/mdfilename", "Go", "internal/mdfilename")
        Component(internal_owned, "14 internal/owned", "Go", "internal/owned")
        Component(internal_packages, "15 internal/packages", "Go", "internal/packages")
        Component(internal_program, "16 internal/program", "Go", "internal/program")
        Component(internal_requirement, "17 internal/requirement", "Go", "internal/requirement")
        Component(internal_sharedconf, "18 internal/sharedconf", "Go", "internal/sharedconf")
        Component(internal_sources, "19 internal/sources", "Go", "internal/sources")
        Component(internal_spell, "20 internal/spell", "Go", "internal/spell")
        Component(internal_textfile, "21 internal/textfile", "Go", "internal/textfile")
        Component(internal_units, "22 internal/units", "Go", "internal/units")
        Component(internal_waiting, "23 internal/waiting", "Go", "internal/waiting")
    }
    Container_Boundary(unreached, "Unreached") {
        Component(internal_acceptance, "24 internal/acceptance", "Go", "internal/acceptance")
    }
    System_Ext(engine, "25 Fitness runner", "engine and go/pkg")
    System_Ext(peers, "26 Peer tools", "each language module's formatters, linters and test runners")

    Rel(developer, engine, "A")
    Rel(engine, check_programs, "B")
    Rel(internal_program, engine, "C")
    Rel(check_programs, engine, "D")
    Rel(check_programs, peers, "E")
    Rel(check_programs, internal_config, "F")
    Rel(check_programs, internal_match, "G")
    Rel(check_programs, internal_program, "H")
    Rel(check_programs, internal_waiting, "I")
    Rel(check_programs, internal_agents, "J")
    Rel(check_programs, internal_sources, "K")
    Rel(check_programs, internal_architecture, "L")
    Rel(check_programs, internal_describe, "M")
    Rel(check_programs, internal_packages, "N")
    Rel(check_programs, internal_git, "O")
    Rel(check_programs, internal_lang, "P")
    Rel(check_programs, internal_findings, "Q")
    Rel(check_programs, internal_sharedconf, "R")
    Rel(check_programs, internal_spell, "S")
    Rel(check_programs, internal_clonedetect, "T")
    Rel(check_programs, internal_requirement, "U")
    Rel(check_programs, internal_owned, "V")
    Rel(check_programs, internal_mdfilename, "W")
    Rel(check_programs, internal_diagrams, "X")
    Rel(check_programs, internal_textfile, "Y")
    Rel(internal_architecture, internal_requirement, "Z")
    Rel(internal_architecture, internal_packages, "AA")
    Rel(internal_architecture, internal_lang, "BB")
    Rel(internal_architecture, internal_units, "CC")
    Rel(internal_architecture, internal_config, "DD")
    Rel(internal_describe, internal_match, "EE")
    Rel(internal_diagrams, internal_match, "FF")
    Rel(internal_lang, internal_units, "GG")
    Rel(internal_lang, internal_packages, "HH")
    Rel(internal_lang, internal_requirement, "II")
    Rel(internal_lang, internal_config, "JJ")
    Rel(internal_owned, internal_agents, "KK")
    Rel(internal_owned, internal_architecture, "LL")
    Rel(internal_owned, internal_packages, "MM")
    Rel(internal_owned, internal_requirement, "NN")
    Rel(internal_requirement, internal_packages, "OO")
    Rel(internal_requirement, internal_sources, "PP")
    Rel(internal_requirement, internal_config, "QQ")
    Rel(internal_textfile, internal_match, "RR")
    Rel(internal_waiting, internal_config, "SS")

    UpdateElementStyle(developer, $bgColor="#334155", $borderColor="#1e293b", $fontColor="#ffffff")
    UpdateElementStyle(check_programs, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_agents, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_architecture, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_clonedetect, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_config, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_describe, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_diagrams, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_findings, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_git, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_lang, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_match, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_mdfilename, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_owned, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_packages, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_program, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_requirement, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_sharedconf, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_sources, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_spell, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_textfile, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_units, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_waiting, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(internal_acceptance, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(engine, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
    UpdateElementStyle(peers, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
```

```mermaid
C4Component
    title Legend

    Person(p, "Person", "Human or agent actor")
    Container_Boundary(cb, "Container boundary") {
        Component(c, "Component", "Tech", "Logical unit")
    }
    System_Ext(e, "External", "Outside our boundary")

    UpdateElementStyle(p, $bgColor="#334155", $borderColor="#1e293b", $fontColor="#ffffff")
    UpdateElementStyle(c, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(e, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
```

Numbers on nodes and letters on arrows match the callout table. Fitness writes each component and each arrow between two from the code.

| # | Description | Why |
| --- | --- | --- |
| 1 | Developer or agent runs `fitness`. | Same entry as the system context. |
| 2 | Holds the code in `cmd/fitness-check-*`. | [cmd/fitness-check-adr-as-issue/doc.go](../../cmd/fitness-check-adr-as-issue/doc.go#L2) proves it. |
| 3 | Holds the code in `internal/agents`. | [internal/agents/agents.go](../../internal/agents/agents.go#L4) proves it. |
| 4 | Holds the code in `internal/architecture`. | [internal/architecture/actors.go](../../internal/architecture/actors.go#L1) proves it. |
| 5 | Holds the code in `internal/clonedetect`. | [internal/clonedetect/clonedetect.go](../../internal/clonedetect/clonedetect.go#L3) proves it. |
| 6 | Holds the code in `internal/config`. | [internal/config/config.go](../../internal/config/config.go#L3) proves it. |
| 7 | Holds the code in `internal/describe`. | [internal/describe/describe.go](../../internal/describe/describe.go#L4) proves it. |
| 8 | Holds the code in `internal/diagrams`. | [internal/diagrams/diagrams.go](../../internal/diagrams/diagrams.go#L4) proves it. |
| 9 | Holds the code in `internal/findings`. | [internal/findings/cut.go](../../internal/findings/cut.go#L1) proves it. |
| 10 | Holds the code in `internal/git`. | [internal/git/git.go](../../internal/git/git.go#L4) proves it. |
| 11 | Holds the code in `internal/lang`. | [internal/lang/golang/coverage/audit.go](../../internal/lang/golang/coverage/audit.go#L1) proves it. |
| 12 | Holds the code in `internal/match`. | [internal/match/match.go](../../internal/match/match.go#L4) proves it. |
| 13 | Holds the code in `internal/mdfilename`. | [internal/mdfilename/mdfilename.go](../../internal/mdfilename/mdfilename.go#L7) proves it. |
| 14 | Holds the code in `internal/owned`. | [internal/owned/owned.go](../../internal/owned/owned.go#L4) proves it. |
| 15 | Holds the code in `internal/packages`. | [internal/packages/packages.go](../../internal/packages/packages.go#L3) proves it. |
| 16 | Holds the code in `internal/program`. | [internal/program/profile.go](../../internal/program/profile.go#L1) proves it. |
| 17 | Holds the code in `internal/requirement`. | [internal/requirement/doc.go](../../internal/requirement/doc.go#L35) proves it. |
| 18 | Holds the code in `internal/sharedconf`. | [internal/sharedconf/sharedconf.go](../../internal/sharedconf/sharedconf.go#L3) proves it. |
| 19 | Holds the code in `internal/sources`. | [internal/sources/sources.go](../../internal/sources/sources.go#L4) proves it. |
| 20 | Holds the code in `internal/spell`. | [internal/spell/dicts.go](../../internal/spell/dicts.go#L1) proves it. |
| 21 | Holds the code in `internal/textfile`. | [internal/textfile/encoding.go](../../internal/textfile/encoding.go#L1) proves it. |
| 22 | Holds the code in `internal/units`. | [internal/units/units.go](../../internal/units/units.go#L6) proves it. |
| 23 | Holds the code in `internal/waiting`. | [internal/waiting/config.go](../../internal/waiting/config.go#L1) proves it. |
| 24 | Holds the code in `internal/acceptance`. | [internal/acceptance/acceptance.go](../../internal/acceptance/acceptance.go#L4) proves it. |
| 25 | The engine, plus `checkkit` and the other shared packages under its `go/pkg`. | Checks import the engine's library, never the reverse. |
| 26 | Tool-wrapper checks exec the real peer tool. | Orchestration, not reimplementation. |
| A | User-facing invocation. | Sole human entry point. |
| B | The engine starts `fitness-check-<name>` with `--root` and `FITNESS_*` context. | One execution model for every check. |
| C | Every run but `--describe` goes to `checkkit.Main`. | The protocol's emit and exit codes live once. |
| D | Checks build on `checkkit`, `walkfs`, `gitx`, `mdx` and the other public packages. | One copy of each helper, pinned by version. |
| E | Tool wrappers exec their peer binary and parse its output. | The check owns tool calls and judgment. |
| F | `Check programs` imports `internal/config`. | [cmd/fitness-check-adr-as-issue/main.go](../../cmd/fitness-check-adr-as-issue/main.go#L8) proves it. |
| G | `Check programs` imports `internal/match`. | [cmd/fitness-check-adr-as-issue/main.go](../../cmd/fitness-check-adr-as-issue/main.go#L9) proves it. |
| H | `Check programs` imports `internal/program`. | [cmd/fitness-check-adr-as-issue/main.go](../../cmd/fitness-check-adr-as-issue/main.go#L10) proves it. |
| I | `Check programs` imports `internal/waiting`. | [cmd/fitness-check-adr-as-issue/main.go](../../cmd/fitness-check-adr-as-issue/main.go#L11) proves it. |
| J | `Check programs` imports `internal/agents`. | [cmd/fitness-check-agent-rules-enforced/edits.go](../../cmd/fitness-check-agent-rules-enforced/edits.go#L8) proves it. |
| K | `Check programs` imports `internal/sources`. | [cmd/fitness-check-agent-rules-enforced/github.go](../../cmd/fitness-check-agent-rules-enforced/github.go#L13) proves it. |
| L | `Check programs` imports `internal/architecture`. | [cmd/fitness-check-architecture-actors/main.go](../../cmd/fitness-check-architecture-actors/main.go#L4) proves it. |
| M | `Check programs` imports `internal/describe`. | [cmd/fitness-check-architecture-actors/main.go](../../cmd/fitness-check-architecture-actors/main.go#L5) proves it. |
| N | `Check programs` imports `internal/packages`. | [cmd/fitness-check-architecture-actors/main.go](../../cmd/fitness-check-architecture-actors/main.go#L6) proves it. |
| O | `Check programs` imports `internal/git`. | [cmd/fitness-check-build-output-untracked/main.go](../../cmd/fitness-check-build-output-untracked/main.go#L13) proves it. |
| P | `Check programs` imports `internal/lang`. | [cmd/fitness-check-checkstyle/main.go](../../cmd/fitness-check-checkstyle/main.go#L5) proves it. |
| Q | `Check programs` imports `internal/findings`. | [cmd/fitness-check-cspell/main.go](../../cmd/fitness-check-cspell/main.go#L14) proves it. |
| R | `Check programs` imports `internal/sharedconf`. | [cmd/fitness-check-cspell/main.go](../../cmd/fitness-check-cspell/main.go#L16) proves it. |
| S | `Check programs` imports `internal/spell`. | [cmd/fitness-check-cspell/main.go](../../cmd/fitness-check-cspell/main.go#L17) proves it. |
| T | `Check programs` imports `internal/clonedetect`. | [cmd/fitness-check-duplicate-code/main.go](../../cmd/fitness-check-duplicate-code/main.go#L9) proves it. |
| U | `Check programs` imports `internal/requirement`. | [cmd/fitness-check-fix-has-failing-test/main.go](../../cmd/fitness-check-fix-has-failing-test/main.go#L13) proves it. |
| V | `Check programs` imports `internal/owned`. | [cmd/fitness-check-markdown-allowlist/main.go](../../cmd/fitness-check-markdown-allowlist/main.go#L15) proves it. |
| W | `Check programs` imports `internal/mdfilename`. | [cmd/fitness-check-markdown-filename-camel-case/main.go](../../cmd/fitness-check-markdown-filename-camel-case/main.go#L5) proves it. |
| X | `Check programs` imports `internal/diagrams`. | [cmd/fitness-check-mermaid-callout-why/main.go](../../cmd/fitness-check-mermaid-callout-why/main.go#L7) proves it. |
| Y | `Check programs` imports `internal/textfile`. | [cmd/fitness-check-no-certain-characters/code.go](../../cmd/fitness-check-no-certain-characters/code.go#L8) proves it. |
| Z | `internal/architecture` imports `internal/requirement`. | [internal/architecture/actors.go](../../internal/architecture/actors.go#L7) proves it. |
| AA | `internal/architecture` imports `internal/packages`. | [internal/architecture/content.go](../../internal/architecture/content.go#L11) proves it. |
| BB | `internal/architecture` imports `internal/lang`. | [internal/architecture/derive.go](../../internal/architecture/derive.go#L8) proves it. |
| CC | `internal/architecture` imports `internal/units`. | [internal/architecture/derive.go](../../internal/architecture/derive.go#L12) proves it. |
| DD | `internal/architecture` imports `internal/config`. | [internal/architecture/generated.go](../../internal/architecture/generated.go#L12) proves it. |
| EE | `internal/describe` imports `internal/match`. | [internal/describe/describe.go](../../internal/describe/describe.go#L7) proves it. |
| FF | `internal/diagrams` imports `internal/match`. | [internal/diagrams/diagrams.go](../../internal/diagrams/diagrams.go#L9) proves it. |
| GG | `internal/lang` imports `internal/units`. | [internal/lang/golang/layout/layout.go](../../internal/lang/golang/layout/layout.go#L15) proves it. |
| HH | `internal/lang` imports `internal/packages`. | [internal/lang/swift/storybook/storybook.go](../../internal/lang/swift/storybook/storybook.go#L15) proves it. |
| II | `internal/lang` imports `internal/requirement`. | [internal/lang/swift/storybook/storybook.go](../../internal/lang/swift/storybook/storybook.go#L16) proves it. |
| JJ | `internal/lang` imports `internal/config`. | [internal/lang/swift/toggle/config.go](../../internal/lang/swift/toggle/config.go#L10) proves it. |
| KK | `internal/owned` imports `internal/agents`. | [internal/owned/owned.go](../../internal/owned/owned.go#L11) proves it. |
| LL | `internal/owned` imports `internal/architecture`. | [internal/owned/owned.go](../../internal/owned/owned.go#L12) proves it. |
| MM | `internal/owned` imports `internal/packages`. | [internal/owned/owned.go](../../internal/owned/owned.go#L13) proves it. |
| NN | `internal/owned` imports `internal/requirement`. | [internal/owned/owned.go](../../internal/owned/owned.go#L14) proves it. |
| OO | `internal/requirement` imports `internal/packages`. | [internal/requirement/paths.go](../../internal/requirement/paths.go#L7) proves it. |
| PP | `internal/requirement` imports `internal/sources`. | [internal/requirement/sections.go](../../internal/requirement/sections.go#L11) proves it. |
| QQ | `internal/requirement` imports `internal/config`. | [internal/requirement/steps.go](../../internal/requirement/steps.go#L3) proves it. |
| RR | `internal/textfile` imports `internal/match`. | [internal/textfile/textfile.go](../../internal/textfile/textfile.go#L15) proves it. |
| SS | `internal/waiting` imports `internal/config`. | [internal/waiting/config.go](../../internal/waiting/config.go#L6) proves it. |
