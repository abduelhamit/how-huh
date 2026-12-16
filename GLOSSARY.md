# how-huh

Terminal commands that turn a plain-language task into a shell command, and a shell command into a plain-language explanation, using an AI **Backend**.

## Language

**How**:
The command that takes a plain-language task and answers with a shell command that does it.
_Avoid_: suggest

**Huh**:
The command that takes a shell command and answers with a plain-language explanation of it.
_Avoid_: explain

**Backend**:
An AI service that **How** and **Huh** send their requests to; Claude is the first.
_Avoid_: provider, model

**Route**:
One way **How** and **Huh** reach a **Backend**, using a credential the user already has. The Claude **Backend** has two: the **API Route** and the **Claude Code Route**.
_Avoid_: path, transport, connection

**API Route**:
The **Route** that calls Claude with the user's own Anthropic API credentials.
_Avoid_: direct path

**Claude Code Route**:
The **Route** that hands the request to the user's own installed, logged-in Claude Code.
_Avoid_: delegation, subscription login

**Shell wrapper**:
The optional shell function, offered on **How**'s first interactive run, through which **How** puts its command on the user's prompt for editing instead of running it.
_Avoid_: shell integration, hook, alias

**Context**:
The facts about the user's machine that **How** and **Huh** send to a **Backend** alongside the user's text.
_Avoid_: environment, metadata
