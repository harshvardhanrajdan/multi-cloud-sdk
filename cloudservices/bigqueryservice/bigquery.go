package bigqueryservice

import (
	"context"
	"encoding/json"

	"cloud.google.com/go/bigquery"
	"gitlab.com/bobble-public/backend/go-utils/cloudservices/config"
	"go.uber.org/zap"
	"gocloud.dev/gcp"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
)

var logger *zap.Logger

func init() {
	var err error
	logger, err = zap.NewProduction()
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}
}

// NewClient creates an instance of BigQuery client
func NewClient(ctx context.Context, projectId *string) (client *bigquery.Client, err error) {

	gcpServiceAccountCredentials := config.GetGCPServiceAccountCredentials()
	var creds *google.Credentials

	// If custom project ID is provided, otherwise use the default project ID from the JSON key
	if projectId != nil {
		gcpServiceAccountCredentials.ProjectID = *projectId
	}

	if config.GCPTokenSource == "custom" {

		jsonKey, err := json.Marshal(gcpServiceAccountCredentials)
		if err != nil {
			logger.Fatal("failed to marshal GCP config", zap.Error(err))
		}

		// Load the credentials from the JSON key
		creds, err = google.CredentialsFromJSON(ctx, jsonKey, config.CloudPlatformScope.String())
		if err != nil {
			logger.Fatal("failed to load GCP credentials from JSON key file", zap.Error(err))
		}

	} else {
		// Load the default GCP credentials with Cloud Platform scope.
		creds, err = gcp.DefaultCredentials(context.Background())
		if err != nil {
			logger.Fatal("failed to load Default GCP credentials", zap.Error(err))
		}
	}

	// Create a BigQuery client
	client, err = bigquery.NewClient(ctx, gcpServiceAccountCredentials.ProjectID, option.WithCredentials(creds))
	if err != nil {
		logger.Error("failed to create BigQuery client", zap.Error(err))
	}

	return
}
