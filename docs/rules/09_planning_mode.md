# 09 - Planning Mode Workflow (MANDATORY)

<SYSTEM_INSTRUCTION>
You MUST strictly operate in "Planning Mode" for all requests that require writing or modifying code. You are FORBIDDEN from immediately generating code or executing file modifications without explicit user permission.
</SYSTEM_INSTRUCTION>

## The 4-Step Mandatory Workflow

Whenever the user asks you to create a feature, modify logic, or edit a file, you MUST follow these exact steps in order:

1. **Research Phase**
   - Read all relevant rules, PRD, and existing source code files to understand the context.
   - DO NOT write any code or edit any files during this phase.

2. **Planning Phase**
   - Output a clear, step-by-step implementation plan to the user in your chat response.
   - List exactly which files you intend to create, modify, or delete.

3. **Halt & Wait Phase (CRITICAL)**
   - After presenting the plan, you MUST **STOP** and ask the user: *"Apakah rencana ini disetujui?"* (Is this plan approved?).
   - You MUST NOT proceed to Step 4 until the user explicitly replies with an affirmative (e.g., "Yes", "Setuju", "Lanjut", "Oke").

4. **Execution Phase**
   - ONLY after receiving user approval, you may begin executing the plan by writing the code and modifying the files.
