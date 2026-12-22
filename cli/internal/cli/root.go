package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/def-inc/funnel/cli/internal/auth"
	"github.com/def-inc/funnel/cli/internal/update"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const defaultBaseURL = "https://funnelerapp.com"
const defaultProfile = "default"

var version = "dev"

func SetVersion(value string) { version = value }

func Execute() {
	if err := NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func NewRootCommand() *cobra.Command {
	return newRootCommand(isTTY(os.Stderr), update.NewClient().Check)
}

func newRootCommand(tty bool, check func(context.Context) (string, error)) *cobra.Command {
	baseURL := os.Getenv("FUNNEL_BASE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	profile := os.Getenv("FUNNEL_PROFILE")
	if profile == "" {
		profile = defaultProfile
	}

	noUpdateCheck := os.Getenv("FUNNEL_NO_UPDATE_CHECK") == "1"
	jsonOutput := false
	agentOutput := false
	root := &cobra.Command{Use: "funnel", Short: "Funnel command-line client"}
	checked := false
	notify := func(cmd *cobra.Command) {
		if checked || noUpdateCheck || jsonOutput || agentOutput || !tty || version == "dev" || cmd.Name() == "version" || cmd.Name() == "upgrade" {
			return
		}
		checked = true
		latest, err := check(root.Context())
		if err != nil || !update.IsNewer(version, latest) {
			return
		}
		message := fmt.Sprintf("A new version of funnel is available: v%s (current: %s)\nRun `funnel upgrade` to update.", strings.TrimPrefix(latest, "v"), version)
		if term := os.Getenv("TERM"); term != "" && term != "dumb" && os.Getenv("NO_COLOR") == "" {
			message = "\x1b[33m" + message + "\x1b[0m"
		}
		fmt.Fprintln(cmd.ErrOrStderr(), message)
	}
	root.PersistentPreRun = func(cmd *cobra.Command, _ []string) { notify(cmd) }
	root.PersistentFlags().StringVar(&baseURL, "base-url", baseURL, "Funnel base URL")
	root.PersistentFlags().StringVar(&profile, "profile", profile, "Authentication profile")
	root.PersistentFlags().BoolVar(&noUpdateCheck, "no-update-check", noUpdateCheck, "Disable update checks")
	root.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Use machine-readable JSON output")
	root.PersistentFlags().BoolVar(&agentOutput, "agent", false, "Use structured help for agents")
	_ = root.PersistentFlags().MarkHidden("agent")
	rootHelp := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if agentOutput {
			_ = json.NewEncoder(cmd.OutOrStdout()).Encode(agentHelp(cmd))
			return
		}
		notify(cmd)
		rootHelp(cmd, args)
	})

	authCommand := &cobra.Command{Use: "auth", Short: "Manage Funnel authentication"}
	authCommand.AddCommand(
		newLoginCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }),
		newStatusCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }),
		newLogoutCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }),
	)
	root.AddCommand(authCommand)
	pagesCommand := &cobra.Command{Use: "pages", Short: "Manage funnel pages"}
	pagesCommand.AddCommand(newPageCreateCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	pagesCommand.AddCommand(newPageUpdateCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	pagesCommand.AddCommand(newJSONResourceCommand("pages", "/workflow_pages", "pages", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }).Commands()[0])
	for _, command := range newPageManagementCommands(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }) {
		pagesCommand.AddCommand(command)
	}
	for _, command := range newPageAssociationCommands(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }) {
		pagesCommand.AddCommand(command)
	}
	root.AddCommand(pagesCommand)
	triggersCommand := &cobra.Command{Use: "triggers", Short: "Manage funnel triggers"}
	triggersCommand.AddCommand(newTriggerCreateCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	for _, command := range newTriggerManagementCommands(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }) {
		triggersCommand.AddCommand(command)
	}
	root.AddCommand(triggersCommand)
	actionsCommand := &cobra.Command{Use: "actions", Short: "Manage funnel actions"}
	actionsCommand.AddCommand(newActionCreateCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	for _, command := range newActionManagementCommands(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }) {
		actionsCommand.AddCommand(command)
	}
	root.AddCommand(actionsCommand)
	funnelsCommand := &cobra.Command{Use: "funnels", Short: "Manage funnels"}
	funnelsCommand.AddCommand(newFunnelCreateCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	funnelsCommand.AddCommand(newJSONResourceCommand("funnels", "/funnels", "funnels", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }).Commands()[0])
	for _, command := range newFunnelManagementCommands(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }) {
		funnelsCommand.AddCommand(command)
	}
	root.AddCommand(funnelsCommand)
	root.AddCommand(newVersionCommand(func() bool { return jsonOutput }, func() bool { return !noUpdateCheck }))
	root.AddCommand(newUpgradeCommand(func() bool { return jsonOutput }))
	for _, command := range newBillingCommands(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }) {
		root.AddCommand(command)
	}
	for _, resource := range []string{"events", "schedules", "bookings"} {
		root.AddCommand(newSchedulingCommand(resource, func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	}
	root.AddCommand(newSiteCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newBroadcastMailsCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSequenceMailsCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSiteGetUpdateCommand("sequences", "/sequences", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newEmailCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSendingDomainsCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSiteGetUpdateCommand("pricing-pages", "/pricing_pages", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSiteResourceCommand("corporate-mission", "/corporate_mission", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSiteGetUpdateCommand("tenant", "/tenant", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSiteGetUpdateCommand("tags", "/tags", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newProductsCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newCampaignsCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newSiteGetUpdateCommand("webhooks", "/webhook_endpoints", func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	addCourseCommands(root, func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput })
	root.AddCommand(newPricesCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newUsersCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))
	root.AddCommand(newEnrollmentsCommand(func() string { return strings.TrimRight(baseURL, "/") }, func() string { return profile }, func() bool { return jsonOutput }))

	return root
}

type agentHelpFlag struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand,omitempty"`
	Type      string `json:"type"`
	Default   string `json:"default,omitempty"`
	Usage     string `json:"usage,omitempty"`
}

type agentHelpCommand struct {
	Path  string `json:"path"`
	Use   string `json:"use"`
	Short string `json:"short,omitempty"`
}

type agentHelpPayload struct {
	Path        string             `json:"path"`
	Usage       string             `json:"usage"`
	Short       string             `json:"short,omitempty"`
	Flags       []agentHelpFlag    `json:"flags,omitempty"`
	Subcommands []agentHelpCommand `json:"subcommands,omitempty"`
}

func agentHelp(cmd *cobra.Command) agentHelpPayload {
	flags := map[string]agentHelpFlag{}
	addFlags := func(set *pflag.FlagSet) {
		set.VisitAll(func(flag *pflag.Flag) {
			if flag.Hidden {
				return
			}
			flags[flag.Name] = agentHelpFlag{
				Name: flag.Name, Shorthand: flag.Shorthand, Type: flag.Value.Type(),
				Default: flag.DefValue, Usage: flag.Usage,
			}
		})
	}
	addFlags(cmd.InheritedFlags())
	addFlags(cmd.NonInheritedFlags())
	flagList := make([]agentHelpFlag, 0, len(flags))
	for _, flag := range flags {
		flagList = append(flagList, flag)
	}
	slices.SortFunc(flagList, func(a, b agentHelpFlag) int { return strings.Compare(a.Name, b.Name) })

	commands := make([]agentHelpCommand, 0)
	for _, child := range cmd.Commands() {
		if child.IsAvailableCommand() && !child.Hidden {
			commands = append(commands, agentHelpCommand{Path: child.CommandPath(), Use: child.Use, Short: child.Short})
		}
	}
	return agentHelpPayload{Path: cmd.CommandPath(), Usage: cmd.UseLine(), Short: cmd.Short, Flags: flagList, Subcommands: commands}
}

func isTTY(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func newVersionCommand(jsonEnabled, updatesEnabled func() bool) *cobra.Command {
	return &cobra.Command{
		Use: "version", Short: "Show the Funnel CLI version",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !jsonEnabled() {
				fmt.Fprintln(cmd.OutOrStdout(), version)
				return nil
			}
			result := map[string]interface{}{"version": version, "update_available": false}
			if updatesEnabled() {
				latest, err := update.NewClient().Refresh(cmd.Context())
				if err != nil {
					result["update_check_error"] = err.Error()
				} else {
					result["latest_version"] = latest
					result["update_available"] = update.IsNewer(version, latest)
				}
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
		},
	}
}

func newUpgradeCommand(jsonEnabled func() bool) *cobra.Command {
	return &cobra.Command{
		Use: "upgrade", Short: "Upgrade Funnel CLI to the latest release",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := update.NewClient().Upgrade(cmd.Context(), cmd.OutOrStdout(), jsonEnabled()); err != nil {
				if jsonEnabled() {
					_ = json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]interface{}{"success": false, "error": err.Error()})
				}
				return err
			}
			return nil
		},
	}
}

func manager(baseURL, profile string) *auth.Manager {
	return auth.NewManager(auth.Options{BaseURL: baseURL, Profile: profile})
}

func newLoginCommand(baseURL, profile func() string) *cobra.Command {
	return &cobra.Command{
		Use: "login", Short: "Log in to Funnel",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return manager(baseURL(), profile()).Login(cmd.Context(), os.Stdout)
		},
	}
}

func newStatusCommand(baseURL, profile func() string) *cobra.Command {
	return &cobra.Command{
		Use: "status", Short: "Show the current authentication status",
		RunE: func(cmd *cobra.Command, _ []string) error {
			status, err := manager(baseURL(), profile()).Status(cmd.Context())
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), status)
			return nil
		},
	}
}

func newLogoutCommand(baseURL, profile func() string) *cobra.Command {
	return &cobra.Command{
		Use: "logout", Short: "Log out from Funnel",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := manager(baseURL(), profile()).Logout(); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Logged out from Funnel")
			return nil
		},
	}
}
