package agentguidance

// The module pilot is retired (see orchestrator_module_uninstall.go); these are
// the only facts about its files the retirement still needs: the known module
// names, and the name of the file each lived in. Modules the ledger does not own
// are never touched.

// orchestratorModuleNames lists every module name the pilot ever installed.
var orchestratorModuleNames = []string{"delegation", "verification", "tracking", "memory", "writer", "prompts", "skills"}

func orchestratorModuleFile(module string) string { return "orchestrator-" + module + ".md" }
