// Implement interface EditorPlugin with:
// - Execute(text string) string
// - Name() string
//
// Implement UpperPlugin, TrimPlugin, and ExclaimPlugin as structs.
// Each struct must satisfy EditorPlugin and report its own required name.
// PluginEditor and createPlugin are complete; do not modify them.
import "strings"

type EditorPlugin interface {
	Execute(text string) string
	Name() string
}

type UpperPlugin struct{}
type TrimPlugin struct{}
type ExclaimPlugin struct{}

func (UpperPlugin) Execute(text string) string {
	return strings.ToUpper(text)
}

func (UpperPlugin) Name() string {
	return "upper"
}

func (TrimPlugin) Execute(text string) string {
	return strings.TrimSpace(text)
}

func (TrimPlugin) Name() string {
	return "trim"
}

func (ExclaimPlugin) Execute(text string) string {
	return text + "!"
}

func (ExclaimPlugin) Name() string {
	return "exclaim"
}

func createPlugin(name string) EditorPlugin {
	available := []EditorPlugin{UpperPlugin{}, TrimPlugin{}, ExclaimPlugin{}}
	for _, plugin := range available {
		if plugin.Name() == name {
			return plugin
		}
	}
	return nil
}

type PluginEditor struct {
	plugins []EditorPlugin
}

func Constructor() PluginEditor {
	return PluginEditor{plugins: []EditorPlugin{}}
}

func (this *PluginEditor) Install(name string) bool {
	plugin := createPlugin(name)
	if plugin == nil {
		return false
	}
	for _, p := range this.plugins {
		if p.Name() == name {
			return false
		}
	}
	this.plugins = append(this.plugins, plugin)
	return true
}

func (this *PluginEditor) Installed() []string {
	out := []string{}
	for _, p := range this.plugins {
		out = append(out, p.Name())
	}
	return out
}

func (this *PluginEditor) PluginCount() int {
	return len(this.plugins)
}

func (this *PluginEditor) Run(text string) string {
	out := text
	for _, p := range this.plugins {
		out = p.Execute(out)
	}
	return out
}
