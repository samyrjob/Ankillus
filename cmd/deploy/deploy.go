package deploy

import (
	initcmd "ankillus/cmd/init"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var DeployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy Ankillus Projects",
	RunE: func(cmd *cobra.Command, args []string) error {

		// Declaration of an instance from Entry
		var entry initcmd.Entry

		// Checking relatively to the dir of the running process the presence of ankillus.yaml
		fileInfo, err := os.Stat("ankillus.yaml")
		if err != nil {
			return err
		}

		// Check if the config file is present and its a regular file
		if fileInfo.Name() == "ankillus.yaml" && fileInfo.Mode().IsRegular() {

			// Definition of the entry instance
			entry.Path, err = filepath.Abs(fileInfo.Name())
			if err != nil {
				return err
			}

			// Definition of the config field of the entry instance
			err = entry.Load()
			if err != nil {
				return err
			}

		}

		// json encoding
		data, err := json.Marshal(entry.Config)
		if err != nil {
			fmt.Println("marshal failed:", err)
			return err
		}
		fmt.Println(string(data))

		request, err := http.NewRequest("POST", "http://127.0.0.1:8319/deploy-request", bytes.NewReader(data))
		if err != nil {
			return err
		}
		request.Header.Set("Content-Type", "application/json")

		var client http.Client
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()

		return nil
	},
}
