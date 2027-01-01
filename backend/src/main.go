package main

import (
	config "ankillus/pkg/configuration"
	"context"
	"control_plane/src/model"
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

	// 1. Database initialization
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbName := os.Getenv("POSTGRES_DB")
	dbPort := os.Getenv("POSTGRES_PORT")

	stringPsqlConnector := fmt.Sprintf("postgres://%s:%s@postgresql:%s/%s?sslmode=disable", user, password, dbPort, dbName)

	// Using pgdriver (recommended)
	sqldb := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithDSN(stringPsqlConnector),
	))

	// 2. Initialize Bun
	db := bun.NewDB(sqldb, pgdialect.New())
	defer db.Close()
	if err := db.PingContext(context.Background()); err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	// 3. Register HTTP handlers

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Health endpoint checked !")
	})
	http.HandleFunc("/deploy-request", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx := r.Context()

		defer r.Body.Close()
		contentRequest, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}
		fmt.Println(string(contentRequest))
		var configuration config.Configuration
		err = json.Unmarshal(contentRequest, &configuration)
		if err != nil {
			log.Printf("JSON unmarshalling failed: %v", err)
			http.Error(w, "Invalid JSON configuration", http.StatusBadRequest)
			return
		}

		log.Printf("JSON unmarshalling succeeded: %d services received",
			len(configuration.Services))

		// Create a helper function for preparing failure results.
		fail := func(operation string, err error) {
			log.Printf("Database operation failed (%s): %v", operation, err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}

		tx, err := db.BeginTx(ctx, &sql.TxOptions{})
		if err != nil {
			log.Printf("Failed to begin transaction%v", err)
			http.Error(w, "Internal Server Error: Failed to begin the deployment's request transaction", http.StatusInternalServerError)
			return

		}
		// Defer a rollback in case anything fails.
		defer tx.Rollback()

		// Using object helper for cleaner syntax
		projectDeployment := &config.ProjectConfiguration{
			ProjectName:        configuration.Project.ProjectName,
			ProjectDescription: configuration.Project.ProjectDescription,
		}

		projectDeploymentToInsert := model.ProjectDeployment{
			ProjectName:        projectDeployment.ProjectName,
			ProjectDescription: projectDeployment.ProjectDescription,
		}

		_, err = tx.NewInsert().Model(&projectDeploymentToInsert).Exec(ctx)

		if err != nil {
			fail("inserting project deployment", err)
			return
		}

		for _, service := range configuration.Services {
			serviceConfiguration := &config.ServiceConfiguration{
				ServiceName:          service.ServiceName,
				Language:             service.Language,
				RuntimeVersion:       service.RuntimeVersion,
				EntryPoints:          service.EntryPoints,
				BuildCommand:         service.BuildCommand,
				StartCommand:         service.StartCommand,
				Ports:                service.Ports,
				EnvironmentVariables: service.EnvironmentVariables,
				Infrastructure:       service.Infrastructure,
			}

			serviceConfigurationToInsert := model.Service{
				ServiceName:          serviceConfiguration.ServiceName,
				Language:             string(serviceConfiguration.Language),
				RuntimeVersion:       serviceConfiguration.RuntimeVersion,
				EntryPoints:          serviceConfiguration.EntryPoints,
				BuildCommand:         serviceConfiguration.BuildCommand,
				StartCommand:         serviceConfiguration.StartCommand,
				Ports:                serviceConfiguration.Ports,
				EnvironmentVariables: serviceConfiguration.EnvironmentVariables,
				CPUs:                 serviceConfiguration.Infrastructure.CPUs,
				Memory:               serviceConfiguration.Infrastructure.Memory,
				Replicas:             serviceConfiguration.Infrastructure.Replicas,
				DeploymentRegion:     string(serviceConfiguration.Infrastructure.DeploymentRegion),
				ProjectDeploymentID:  projectDeploymentToInsert.ID,
			}

			_, err = tx.NewInsert().Model(&serviceConfigurationToInsert).Exec(ctx)
			if err != nil {
				fail("inserting service", err)
				return
			}
		}

		// Commit the transaction.
		if err = tx.Commit(); err != nil {
			fail("committing deployment transaction", err)
			return
		}

		fmt.Fprintln(w, "Deployment successfully saved")

	})

	// 4. Start HTTP server
	port := os.Getenv("PORT")
	fmt.Println("Server is running on port" + port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(`0.0.0.0:%s`, port), nil))
}
