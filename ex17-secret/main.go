package main

import (
	"fmt"
	"gophercises.local/secret"
	"log"
	"os"
	"path"

	"github.com/spf13/cobra"
)

func secretsPath() string {
	homePath, err := os.UserHomeDir()
	if err != nil {
		return "secrets.json"
	}
	return path.Join(homePath, "secrets.json")
}

var RootCmd = &cobra.Command{
	Use:   "secret",
	Short: "Secret is an API key and other secrets manager",
}

var encodingKey string

var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Gets a secret in your secret storage",
	Run: func(cmd *cobra.Command, args []string) {
		v := secret.FileVault(encodingKey, secretsPath())
		key := args[0]
		value, err := v.Get(key)
		if err != nil {
			fmt.Println("no value set")
			return
		}
		fmt.Printf("%s = %s\n", key, value)
	},
}

var setCmd = &cobra.Command{
	Use:   "set",
	Short: "Sets a secret in your secret storage",
	Run: func(cmd *cobra.Command, args []string) {
		v := secret.FileVault(encodingKey, secretsPath())
		key, value := args[0], args[1]
		err := v.Set(key, value)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Value set successfully!")
	},
}

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "Displays a secrets list in terminal",
	Run: func(cmd *cobra.Command, args []string) {
		v := secret.FileVault(encodingKey, secretsPath())
		list, err := v.List()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(list)
	},
}

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Removes a secret in your secret storage",
	Run: func(cmd *cobra.Command, args []string) {
		v := secret.FileVault(encodingKey, secretsPath())
		key := args[0]
		err := v.Remove(key)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Value remove successfully!")
	},
}

func init() {
	RootCmd.PersistentFlags().StringVarP(&encodingKey, "key", "k", "", "the key to use when encoding and decoding secrets")
	RootCmd.AddCommand(getCmd, setCmd, lsCmd, rmCmd)
}

func main() {
	if err := RootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
