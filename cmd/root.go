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

	"github.com/jose78/go-fileloader"
	"github.com/jose78/kubectl-replace/commons"
	"github.com/jose78/kubectl-replace/utils"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "replace",
	Short: "Template a manifest using a file vars and deploy it to Kubernetes",
	Long: `kubectl-replace is a kubectl plugin designed to simplify the deployment of Kubernetes manifests using templates. This tool allows developers and Kubernetes operators to template their YAML or JSON manifests using variables defined in external files, facilitating the management of dynamic and reusable configurations in development, staging, and production environments.\
	
	Usage example:
    kubectl replace path_to_file_template path_to_file_var `,
	Run: func(cmd *cobra.Command, args []string) {
		// Get flags
		templateFile, _ := cmd.Flags().GetString("template-file")
		templateGit, _ := cmd.Flags().GetString("template-git")
		templateURL, _ := cmd.Flags().GetString("template-url")

		varsFile, _ := cmd.Flags().GetString("vars-file")
		varsGit, _ := cmd.Flags().GetString("vars-git")
		varsURL, _ := cmd.Flags().GetString("vars-url")

		// Validate: exactly one template source and set enum
		templateCount := 0
		var selectedTemplate string
		var templateEnum utils.SrcEnum
		if templateFile != "" {
			templateCount++
			selectedTemplate = templateFile
			templateEnum = utils.FILE
		}
		if templateGit != "" {
			templateCount++
			selectedTemplate = templateGit
			templateEnum = utils.GIT
		}
		if templateURL != "" {
			templateCount++
			selectedTemplate = templateURL
			templateEnum = utils.URL
		}
		if templateCount != 1 {
			fmt.Println("Error: Exactly one template source must be specified (--template-file, --template-git, or --template-url)")
			return
		}

		// Validate: exactly one vars source and set enum
		varsCount := 0
		var selectedVars string
		var varsEnum utils.SrcEnum
		if varsFile != "" {
			varsCount++
			selectedVars = varsFile
			varsEnum = utils.FILE
		}
		if varsGit != "" {
			varsCount++
			selectedVars = varsGit
			varsEnum = utils.GIT
		}
		if varsURL != "" {
			varsCount++
			selectedVars = varsURL
			varsEnum = utils.URL
		}
		if varsCount != 1 {
			fmt.Println("Error: Exactly one vars source must be specified (--vars-file, --vars-git, or --vars-url)")
			return
		}

		// Set global enums
		utils.TemplateFileEnum = templateEnum
		utils.VarFileEnum = varsEnum

		// Process based on type
		fmt.Printf("Processing template: %s (type: %s)\n", selectedTemplate, templateEnum.Evaluate(""))
		fmt.Printf("Processing vars: %s (type: %s)\n", selectedVars, varsEnum.Evaluate(""))



		FileMapperFactory(varsEnum.Evaluate(selectedVars)).Load()
		

		// Aquí va la lógica real de reemplazo usando replace package
		// Ejemplo: err := utils.ProcessTemplate(selectedTemplate, selectedVars)
		// if err != nil { ... }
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
			fmt.Printf("kubectl-replace version: %s\n", version)
		},
	})

	err := rootCmd.Execute()
	if err != nil {
		commons.ErrorGeneric.BuildMsgError(err).KO()
	}
}

var KubePath string

func init() {
	rootCmd.Flags().StringP("template-file", "t", "", "Path to the local template file (e.g., ./deployment.yaml). Cannot be used with --template-git or --template-url.")
	rootCmd.Flags().String("template-git", "", "Git URL or reference to the template file in a repository (e.g., https://github.com/user/repo/raw/main/template.yaml). Cannot be used with --template-file or --template-url.")
	rootCmd.Flags().String("template-url", "", "URL to the template file (e.g., https://example.com/template.yaml). Cannot be used with --template-file or --template-git.")

	rootCmd.Flags().StringP("vars-file", "V", "", "Path to the local variables file (e.g., ./vars.yaml). Cannot be used with --vars-git or --vars-url.")
	rootCmd.Flags().String("vars-git", "", "Git URL or reference to the variables file in a repository (e.g., https://github.com/user/repo/raw/main/vars.yaml). Cannot be used with --vars-file or --vars-url.")
	rootCmd.Flags().String("vars-url", "", "URL to the variables file (e.g., https://example.com/vars.yaml). Cannot be used with --vars-file or --vars-git.")
}
