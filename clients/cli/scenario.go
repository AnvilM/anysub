package main

import "fmt"

func (c *cli) scenario(args []string) error {
	name, args, err := subcommand("scenario", args)
	if err != nil {
		return err
	}
	switch name {
	case "list":
		return c.scenarioList(args)
	case "check":
		return c.scenarioCheck(args)
	default:
		return errUnknownCommand
	}
}

func (c *cli) scenarioList(args []string) error {
	if _, err := parseExactly(c.newFlags("scenario list"), args, 0); err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	scenarios, err := a.ListScenarios()
	if err != nil {
		return err
	}
	for _, scenario := range scenarios {
		fmt.Fprintln(c.stdout, scenario.Name)
	}
	return nil
}

func (c *cli) scenarioCheck(args []string) error {
	positional, err := parseExactly(c.newFlags("scenario check"), args, 1)
	if err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	return a.CheckScenario(positional[0])
}
