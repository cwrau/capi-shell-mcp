package kubectlargs

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"k8s.io/cli-runtime/pkg/genericiooptions"
	kubectlcmd "k8s.io/kubectl/pkg/cmd"
)

func kubectlTree() *cobra.Command {
	return kubectlcmd.NewKubectlCommand(kubectlcmd.KubectlOptions{IOStreams: genericiooptions.NewTestIOStreamsDiscard()})
}

func walkCommands(c *cobra.Command, path []string, fn func(path []string, c *cobra.Command)) {
	if len(path) > 0 {
		fn(path, c)
	}
	for _, sub := range c.Commands() {
		walkCommands(sub, append(slices.Clip(path), sub.Name()), fn)
	}
}

func spellings(path []string, c *cobra.Command) []string {
	parent := strings.Join(path[:len(path)-1], " ")
	out := []string{strings.Join(path, " ")}
	for _, alias := range c.Aliases {
		out = append(out, strings.TrimSpace(parent+" "+alias))
	}
	return out
}

func deniedByAncestor(path []string) bool {
	for i := 1; i <= len(path); i++ {
		if _, ok := deniedCommands[strings.Join(path[:i], " ")]; ok {
			return true
		}
	}
	return false
}

func kubectlFlags(c *cobra.Command) map[string]*pflag.Flag {
	out := map[string]*pflag.Flag{}
	add := func(f *pflag.Flag) { out["--"+f.Name] = f }
	c.LocalFlags().VisitAll(add)
	c.InheritedFlags().VisitAll(add)
	return out
}

func TestEveryKubectlCommandIsAllowedOrDenied(t *testing.T) {
	walkCommands(kubectlTree(), nil, func(path []string, c *cobra.Command) {
		names := spellings(path, c)
		allowed := 0
		for _, name := range names {
			if _, ok := commands[name]; ok {
				allowed++
			}
		}
		switch {
		case allowed == len(names):
		case allowed > 0:
			t.Errorf("kubectl %s: only some of its spellings %q are allowed", names[0], names)
		case deniedByAncestor(path), isParent(names[0]):
		default:
			t.Errorf("kubectl %s is neither allowed nor denied: add it to commands or to deniedCommands with a reason", names[0])
		}
	})
}

func TestAllowedAndDeniedCommandsExistInKubectl(t *testing.T) {
	root := kubectlTree()
	for path := range commands {
		if c, rest, err := root.Find(strings.Fields(path)); err != nil || len(rest) > 0 || c == root {
			t.Errorf("allowed command %q does not exist in kubectl", path)
		}
	}
	for path := range deniedCommands {
		if c, rest, err := root.Find(strings.Fields(path)); err != nil || len(rest) > 0 || c == root {
			t.Errorf("denied command %q does not exist in kubectl", path)
		}
	}
}

func TestEveryFlagOfAnAllowedCommandIsAllowedOrDenied(t *testing.T) {
	root := kubectlTree()
	for path, specs := range commands {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil {
			continue
		}
		allowed := map[string]spec{}
		for _, s := range append(slices.Clip(specs), globalFlags...) {
			allowed[s.long] = s
		}
		for long, f := range kubectlFlags(c) {
			if _, ok := allowed[long]; ok {
				continue
			}
			if _, ok := deniedFlags[long]; !ok {
				t.Errorf("kubectl %s %s is neither allowed nor denied: add it to the command's flags or to deniedFlags with a reason", path, long)
			}
			if short := "-" + f.Shorthand; f.Shorthand != "" {
				if _, ok := deniedFlags[short]; !ok {
					t.Errorf("kubectl %s %s (%s) is denied, but its short form has no reason in deniedFlags", path, short, long)
				}
			}
		}
	}
}

func TestAllowedFlagsParseLikeKubectl(t *testing.T) {
	root := kubectlTree()
	for path, specs := range commands {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil {
			continue
		}
		flags := kubectlFlags(c)
		for _, s := range append(slices.Clip(specs), globalFlags...) {
			f, ok := flags[s.long]
			if !ok {
				t.Errorf("kubectl %s has no flag %s", path, s.long)
				continue
			}
			wantShort := ""
			if f.Shorthand != "" {
				wantShort = "-" + f.Shorthand
			}
			if s.short != wantShort {
				t.Errorf("kubectl %s %s: short form %q, kubectl has %q", path, s.long, s.short, wantShort)
			}
			isBool := f.Value.Type() == "bool"
			if s.value == isBool {
				t.Errorf("kubectl %s %s: value=%v, but kubectl's type is %s", path, s.long, s.value, f.Value.Type())
			}
			if isBool && f.NoOptDefVal != "true" {
				t.Errorf("kubectl %s %s: bool without the implicit value true (%q)", path, s.long, f.NoOptDefVal)
			}
			if !isBool && f.NoOptDefVal != "" {
				t.Errorf("kubectl %s %s: kubectl gives it an implicit value %q, so a following token would not be its value", path, s.long, f.NoOptDefVal)
			}
		}
	}
}

func TestEveryDeniedFlagExistsOnAnAllowedCommand(t *testing.T) {
	root := kubectlTree()
	seen := map[string]bool{}
	for path := range commands {
		if c, _, err := root.Find(strings.Fields(path)); err == nil {
			for long, f := range kubectlFlags(c) {
				seen[long] = true
				if f.Shorthand != "" {
					seen["-"+f.Shorthand] = true
				}
			}
		}
	}
	for long := range deniedFlags {
		if !seen[long] {
			t.Errorf("denied flag %s is not a flag of any allowed command", long)
		}
	}
}
