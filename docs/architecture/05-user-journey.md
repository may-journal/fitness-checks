# User Journey

## Legend

```mermaid
flowchart TB
    subgraph types["Node types"]
        persona((1 Persona)):::persona
        screen[2 Screen]:::screen
        action(3 Action):::action
        system[(4 System)]:::system
        finding[5 Finding]:::blocked
    end

    classDef persona fill:#eef2ff,stroke:#6366f1,color:#312e81,stroke-width:2px
    classDef screen fill:#f8fafc,stroke:#64748b,color:#1e293b,stroke-width:2px
    classDef action fill:#fff7ed,stroke:#f97316,color:#9a3412,stroke-width:2px
    classDef system fill:#ecfdf5,stroke:#10b981,color:#064e3b,stroke-width:2px
    classDef blocked fill:#fef2f2,stroke:#ef4444,color:#991b1b,stroke-width:2px

    style types fill:#ffffff,stroke:#e2e8f0,color:#475569,stroke-width:1px
```

Numbers match the callout table. "Screen" is terminal output, since each check is a command-line program.

| #   | Description | Why                                                        |
| --- | ----------- | ---------------------------------------------------------- |
| 1   | Persona     | Developer or AI agent; same command, same exit codes.     |
| 2   | Screen      | What the invoker sees printed to the terminal.             |
| 3   | Action      | A command or file edit the invoker performs.               |
| 4   | System      | A check program's step: judge, report, exit.               |
| 5   | Finding     | A red result that sends the invoker back to fix.           |

## Journey

Each node is one whole requirement doc, grouped by phase. Nodes between `journey-nodes` markers are generated from the docs the start marker lists. Run `fitness architecture-journey --fix` to rewrite them. The phases, edges and callout table are hand-written.

```mermaid
flowchart TB
    dev((1 Developer or agent)):::persona

    subgraph get["Get the checks"]
        %% journey-nodes:start 0001 0002 0009 0013 0014 0015 0016 0018 0019 0020 0021 0022 0023
        req0001[(2 Checks Release And Install On Their Own<br/>Req 0001)]:::system
        req0002[(3 Checks Run Only Where They Apply<br/>Req 0002)]:::system
        req0009[(5 Releases Wake The Org Rerun<br/>Req 0009)]:::system
        req0013[(8 Prose Checks Judge Every Text File<br/>Req 0013)]:::system
        req0014[(9 Prose Checks Keep Verdicts Beside Other Checks<br/>Req 0014)]:::system
        req0015[(10 Checks Rerun Only For Files They Read<br/>Req 0015)]:::system
        req0016[(11 Engine Bumps Follow Its Release<br/>Req 0016)]:::system
        req0018[(13 Releases Publish One Bundle<br/>Req 0018)]:::system
        req0019[(14 The Local Profile Runs Apart<br/>Req 0019)]:::system
        req0020[(15 Findings Sit On Their Line<br/>Req 0020)]:::system
        req0021[(16 Base Comparisons Stay Cheap<br/>Req 0021)]:::system
        req0022[(17 Picking Tests Stays Cheap<br/>Req 0022)]:::system
        req0023[(18 Checks Find A Repo's Own Source<br/>Req 0023)]:::system
        %% journey-nodes:end
    end

    subgraph judge["Keep the docs"]
        %% journey-nodes:start 0008 0010 0012 0017 0170
        req0008[(4 Check Docs Are Markdown<br/>Req 0008)]:::system
        req0010[(6 Requirement Docs Say Each Thing Once<br/>Req 0010)]:::system
        req0012[(7 Describe Answers Are Compared<br/>Req 0012)]:::system
        req0017[(12 Monorepo Packages Keep Their Own Architecture<br/>Req 0017)]:::system
        req0170[(19 One Check's Fix Passes The Others<br/>Req 0170)]:::system
        %% journey-nodes:end
    end

    red[20 Finding names the file, the line and the fix<br/>Req 0002, 0008, 0020]:::blocked

    dev -->|A| req0001
    req0001 --> req0002
    req0002 --> req0013
    req0013 --> req0014
    req0014 --> req0015
    req0015 --> req0009
    req0009 --> req0016
    req0016 --> req0018
    req0018 --> req0019
    req0019 --> req0020
    req0020 --> req0021
    req0021 --> req0022
    req0022 --> req0023
    req0009 -->|B| judge
    judge --> red
    red -->|C| req0002
    judge -->|D| req0001

    classDef persona fill:#eef2ff,stroke:#6366f1,color:#312e81,stroke-width:2px
    classDef screen fill:#f8fafc,stroke:#64748b,color:#1e293b,stroke-width:2px
    classDef action fill:#fff7ed,stroke:#f97316,color:#9a3412,stroke-width:2px
    classDef system fill:#ecfdf5,stroke:#10b981,color:#064e3b,stroke-width:2px
    classDef blocked fill:#fef2f2,stroke:#ef4444,color:#991b1b,stroke-width:2px

    style get fill:#ffffff,stroke:#e2e8f0,color:#475569,stroke-width:1px
    style judge fill:#ffffff,stroke:#e2e8f0,color:#475569,stroke-width:1px
```

Numbers match the callout table. System context: [01-system-context.md](01-system-context.md). Code: [04-code.md](04-code.md).

| #   | Description                                        | Type      | Why                                                                    |
| --- | -------------------------------------------------- | --------- | ---------------------------------------------------------------------- |
| 1   | Developer or AI agent.                             | Persona   | Agents run the same command as a person.                               |
| 2   | Each check builds and tests with its own version.  | System    | A person takes one check's fix without the others.                     |
| 3   | Each check judges only the files it fits.          | System    | Any repo runs every check with nothing to configure, fast at any size. |
| 4   | Check docs and their move to Markdown.             | System    | People edit each rule as Markdown that GitHub renders.                 |
| 5   | A published bundle wakes the org's fitness rerun.  | System    | No open pull request keeps a green from before the release.            |
| 6   | Requirement docs say each thing once.              | System    | A repeat tells the author to group steps, so each doc reads once.      |
| 7   | A release's describe answer is compared with the batch's. | System    | A batch of docs and tests moves no check's answer.                    |
| 8   | The prose checks judge every text file.            | System    | Copy in any format meets the same limits as a doc.                     |
| 9   | A source file keeps its verdict beside other checks. | System    | A shared view of a file never hides its copy.                          |
| 10  | An edit starts only the checks that read it.       | System    | A doc edit waits only on the checks and tests that read it.           |
| 11  | A fitness-runner release opens the `go.mod` bump.  | System    | The checks build on each engine release with no timer to find it.      |
| 12  | Each monorepo package keeps its own architecture.  | System    | A package's views and docs move with its code, judged on their own.    |
| 13  | Each release publishes every check as one bundle.  | System    | Fitness downloads one file for every check, not one per check.         |
| 14  | A universal run skips the local profile.           | System    | An adopter runs the universal checks alone.                            |
| 15  | A finding sits on the line its check knows.        | System    | A person reads the problem inline in the pull request.                 |
| 16  | A base comparison costs the same for many docs.     | System    | A new doc never slows a check that reads the base branch.              |
| 17  | Picking a commit's tests costs the same for many files. | System    | A big commit waits on its tests and nothing else.                      |
| 18  | Checks find a repo's own source in any language.   | System    | A check of source leaves out tests and copied code.                    |
| 19  | One check's fix passes the others.                 | System    | An edit one check asks for never fails another.                        |
| 20  | A red row in the results table.                    | Finding   | Each finding says where it is and what to change.                      |
| A   | Run `fitness`, a hook or one check in any repo.    | Connector | The engine installs the latest release first.                          |
| B   | Every check that fits the change runs.             | Connector | A check that does not fit passes with zero files.                      |
| C   | Fix the code, not the check, and rerun.            | Connector | The check measures the real code, so the code changes.                 |
| D   | A green change merges and CI releases it.          | Connector | The loop closes: a release reaches every repo.                         |
