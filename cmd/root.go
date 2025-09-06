package cmd

import (
	"calculator/internal/calculator"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "calculator",
	Short: "a poc calculator",
	Run:   runRoot,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

var expressionFormat string

func init() {
	rootCmd.PersistentFlags().StringVarP(&expressionFormat, "format", "f", string(calculator.Postfix), "expression format (default: postfix)")
}

func runRoot(cmd *cobra.Command, args []string) {
	if len(args) == 0 || args[0] == "" {
		fmt.Println("please provide a mathematical operation")
		return
	}
	expr := args[0]
	cal, err := calculator.NewCalculator(calculator.ExprFormat(expressionFormat))
	if err != nil {
		fmt.Println(err)
		return
	}
	if val, err := cal.Calc(expr); err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("%s = %.2f\n", expr, val)
	}
}
