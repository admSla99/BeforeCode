package main

import "github.com/spf13/cobra"

func newCommentCmd() *cobra.Command {
	var ref, text string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "comment <id> [--ref <ref>] [-m <text>]",
		Short: "Comment on a plan without asking anyone",
		Long: `Comment on a plan: a Message that addresses nobody. Unlike a Question from
bfc ask it is never open and never blocks bfc approve; bfc reply answers it
in its Thread. --ref names the part of the plan it is about: intent.md,
plan.md, plan.md#<heading anchor>, plan.md#AC-<n> or checks/<check ULID>
(bfc show --json lists them under refs). The text comes from -m or, without
it, from stdin. Prints the ULID of the Message.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newMessage(nil, ref)
			if err != nil {
				return err
			}
			body, err := messageText(cmd, text)
			if err != nil {
				return err
			}
			s, err := openPlans(cmd, forWriting)
			if err != nil {
				return err
			}
			v, err := resolvePlan(cmd.Context(), s, args[0])
			if err != nil {
				return err
			}
			c.Body = body
			m, err := writeMessage(cmd, s, v, "comment", c, false)
			if err != nil {
				return err
			}
			return printMessage(cmd, v, m, asJSON)
		},
	}
	cmd.Flags().StringVar(&ref, "ref", "", "the part of the plan the comment is about")
	cmd.Flags().StringVarP(&text, "message", "m", "", "the text of the comment (default: read from stdin)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the Message as JSON for scripts and agents")
	return cmd
}
