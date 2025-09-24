/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"strings"
	"github.com/spf13/cobra"
)


var(
	uppercase bool
	reverse bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "textfmt [text]",
	Short: "A simple text formatter ",
	Long: `textfmt is a CLI tool for formatting and analyzing text.

You can provide text as arguments or pipe it in via stdin.
Multiple formatting options can be applied simultaneously.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
	Args: cobra.ArbitraryArgs,
	Run: runTextFormatter,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func init(){
	rootCmd.Flags().BoolVar(&uppercase, "upper",false,"Converts text to uppercase")
	rootCmd.Flags().BoolVarP(&reverse, "reverse","r",false,"Reverse the text")
}
func runTextFormatter(cmd *cobra.Command, args[]string){
	var text string
	if len(args)>0{
		text = strings.Join(args, " ");
	}
	if text==""{
		fmt.Println("Please provide some text to format.")
	}
	result:=text;

	if uppercase{
		result = strings.ToUpper(result)
	}
	if reverse{
		result = reverseStr(result)
	}
	fmt.Println(result)
}
func reverseStr(s string) string{
	ans:=""
	for _,char := range s{
		ans=string(char)+ans
	}
	return ans
}
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}



