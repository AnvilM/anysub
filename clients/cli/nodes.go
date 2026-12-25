package main

import (
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
)

// cell keeps a text of a subscription inside its table cell.
var cell = strings.NewReplacer("\t", " ", "\r", " ", "\n", " ")

func (c *cli) nodes(args []string) error {
	positional, err := parseExactly(c.newFlags("nodes"), args, 1)
	if err != nil {
		return err
	}
	a, err := c.open()
	if err != nil {
		return err
	}
	nodes, warnings, err := a.Preview(c.ctx, positional[0])
	c.printWarnings(warnings)
	if err != nil || len(nodes) == 0 {
		return err
	}
	table := tabwriter.NewWriter(c.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "\tTAG\tTYPE\tSERVER\tPORT\tSOURCE\tMEMBERS")
	for _, node := range nodes {
		mark := ""
		if node.Selected {
			mark = "*"
		}
		port := ""
		if node.Port != 0 {
			port = strconv.Itoa(int(node.Port))
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			mark, cell.Replace(node.Tag), node.Type, cell.Replace(node.Server), port,
			node.Source, cell.Replace(strings.Join(node.Members, ", ")))
	}
	return table.Flush()
}
