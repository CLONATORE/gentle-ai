package sdd

import "github.com/gentleman-programming/gentle-ai/internal/model"

// PhaseInstructionFilename keeps Claude's planning executors readable without
// registering them as skills that shadow their same-name slash commands.
func PhaseInstructionFilename(agent model.AgentID, phase string) string {
	if agent == model.AgentClaudeCode {
		switch phase {
		case "sdd-propose", "sdd-spec", "sdd-design", "sdd-tasks":
			return "PHASE.md"
		}
	}
	return "SKILL.md"
}

type OpenCodeCommand struct {
	Name        string
	Description string
	Body        string
}

func OpenCodeCommands() []OpenCodeCommand {
	return []OpenCodeCommand{
		{Name: "sdd-init", Description: "Initialize SDD context", Body: "/sdd-init"},
		{Name: "sdd-new", Description: "Start a new SDD change", Body: "/sdd-new ${change-name}"},
		{Name: "sdd-continue", Description: "Continue next pending artifact", Body: "/sdd-continue ${change-name}"},
		{Name: "sdd-explore", Description: "Explore an idea before committing", Body: "/sdd-explore ${topic}"},
		{Name: "sdd-propose", Description: "Write a change proposal", Body: "/sdd-propose ${change-name}"},
		{Name: "sdd-spec", Description: "Write requirements and acceptance scenarios", Body: "/sdd-spec ${change-name}"},
		{Name: "sdd-design", Description: "Create the technical design", Body: "/sdd-design ${change-name}"},
		{Name: "sdd-tasks", Description: "Create the implementation task checklist", Body: "/sdd-tasks ${change-name}"},
		{Name: "sdd-ff", Description: "Generate all planning artifacts", Body: "/sdd-ff ${change-name}"},
		{Name: "sdd-apply", Description: "Implement tasks", Body: "/sdd-apply ${change-name}"},
		{Name: "sdd-verify", Description: "Verify implementation", Body: "/sdd-verify ${change-name}"},
		{Name: "sdd-archive", Description: "Archive completed change", Body: "/sdd-archive ${change-name}"},
		{Name: "sdd-onboard", Description: "Guided SDD walkthrough", Body: "/sdd-onboard"},
	}
}
