/*
Copyright © 2025 Jose Clavero Anderica (jose.clavero.anderica@gmail.com)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"fmt"

	"github.com/jose78/kubectl-replace/commons"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "replace",
	Short: "Template a manifest using a file vars and deploy it to Kubernetes",
	Long:  `kubectl-replace is a kubectl plugin designed to simplify the deployment of Kubernetes manifests using templates. This tool allows developers and Kubernetes operators to template their YAML or JSON manifests using variables defined in external files, facilitating the management of dynamic and reusable configurations in development, staging, and production environments.\
	
	Usage example:
    kubectl replace path_to_file_template path_to_file_var `,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Version ")
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(version string) {
	// Add the version command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Prints the application version",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("kubectl-replace version: %s\n", version)
		},
	})
	
	err := rootCmd.Execute()
	if err != nil {
		commons.ErrorGeneric.BuildMsgError(err).KO()
	}
}


func init() {
	fmt.Println("HELLO FROM INIT :D ")
}