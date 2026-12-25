package main

func (c *cli) generate(args []string) error {
	var urls list
	flags := c.newFlags("generate")
	flags.Var(&urls, "url", "subscription URL, repeatable")
	scenario := flags.String("scenario", "", "scenario, the default one if absent")
	output := flags.String("output", "", "write the result to this file instead of stdout")
	dryRun := flags.Bool("dry-run", false, "print the result, write and validate nothing")
	if _, err := parseExactly(flags, args, 0); err != nil {
		return err
	}
	if len(urls) == 0 {
		return usageError(flags.Name())
	}
	path, err := absolute(*output)
	if err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	outcome, err := a.Generate(c.ctx, urls, *scenario, path, *dryRun)
	c.printWarnings(outcome.Warnings)
	if err != nil || outcome.Path != "" {
		return err
	}
	_, err = c.stdout.Write(outcome.Output)
	return err
}
