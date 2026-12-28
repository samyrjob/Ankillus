package main

import (
	config "ankillus/pkg/configuration"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func main() {

	// API routes

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Health endpoint checked !")
	})
	http.HandleFunc("/deploy-request", func(w http.ResponseWriter, r *http.Request) {
		ctx := context.Background()
		if r.Method == http.MethodPost {
			defer r.Body.Close()
			fmt.Fprintf(w, "POST request received successfully")
			contentRequest, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "Failed to read request body", http.StatusBadRequest)
				return
			}
			fmt.Println(string(contentRequest))
			var configuration config.Configuration
			err = json.Unmarshal(contentRequest, &configuration)
			if err != nil {
				return
			}

			user := os.Getenv("POSTGRES_USER")
			password := os.Getenv("POSTGRES_PASSWORD")
			dbName := os.Getenv("POSTGRES_DB")
			dbPort := os.Getenv("POSTGRES_PORT")

			stringPsqlConnector := fmt.Sprintf("postgres://%s:%s@postgresql:%s/%s?sslmode=disable", user, password, dbPort, dbName)

			// Using pgdriver (recommended)
			sqldb := sql.OpenDB(pgdriver.NewConnector(
				pgdriver.WithDSN(stringPsqlConnector),
			))
			db := bun.NewDB(sqldb, pgdialect.New())

			// Using object helper for cleaner syntax
			projectDeployment := &config.ProjectConfiguration{
				ProjectName:        configuration.Project.ProjectName,
				ProjectDescription: configuration.Project.ProjectDescription,
			}

			_, err = db.NewInsert().Model(projectDeployment).Exec(ctx)
			if err != nil {
				panic(err)
			}

		} else {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Method Not allowed", http.StatusMethodNotAllowed)
			return

		}
	})

	port := os.Getenv("PORT")
	fmt.Println("Server is running on port" + port)

	// Start server on port specified above
	log.Fatal(http.ListenAndServe(fmt.Sprintf(`0.0.0.0:%s`, port), nil))
}
