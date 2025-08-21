# multi-cloud-sdk

This repository holds all the utility functions/middlewares for multi-cloud operations, providing unified interfaces for different cloud providers.

## Logging

This SDK uses [Uber's Zap](https://github.com/uber-go/zap) for structured logging. All cloud services automatically initialize a production logger that provides:

- Structured JSON logging
- High performance logging
- Configurable log levels
- Structured error logging with context

### Usage

The logger is automatically initialized in each service package. You can access it directly or configure it as needed:

```golang
import "go.uber.org/zap"

// The logger is automatically initialized in each service
// You can also create your own logger instance
logger, err := zap.NewProduction()
if err != nil {
    panic("failed to initialize logger: " + err.Error())
}
```

## Migration from Legacy Logging

This SDK has been migrated from the legacy logging package to Uber's Zap logger for better performance and structured logging capabilities. The migration includes:

- **Automatic logger initialization** in each service package
- **Structured JSON logging** with context
- **High-performance logging** with minimal overhead
- **Consistent error logging** across all cloud services

## Dependencies

This SDK requires the following dependencies:

- `go.uber.org/zap` - For structured logging
- `cloud.google.com/go/*` - For Google Cloud Platform services
- `github.com/aws/aws-sdk-go` - For AWS services
- `gocloud.dev/*` - For cloud-agnostic interfaces
- `github.com/spf13/viper` - For configuration management
- `github.com/mitchellh/mapstructure` - For configuration mapping





## Cloud Storage Service

The storageservice package provides utilities for interacting with cloud storage services like Google Cloud Storage (GCS) and Amazon S3. To use this package, follow these steps:

1. Get the package

    ```golang
    go get github.com/multi-cloud-sdk/cloudservices/storageservice
    ```

2. Import package to file

    ```golang
    import storageservice "github.com/multi-cloud-sdk/cloudservices/storageservice"
    import config "github.com/multi-cloud-sdk/cloudservices/config"
    ```

3. Use the required functions

    ```golang

    // Set the cloud provider name from the env variable
    config.SetCloudProviderName()

    // Upload a file to cloud storage
    storageservice.NewStorage(ctx, bucketName, projectId, storageOptions).Upload(ctx, srcPath, destPath, writerOptions)

    // Download a file from cloud storage
    storageservice.NewStorage(ctx, bucketName, projectId, storageOptions).Download(ctx, srcPath, destPath)

    // Delete a file from cloud storage
    storageservice.NewStorage(ctx, bucketName, projectId, storageOptions).Delete(ctx, path)
    ```

    **Note:** All operations are automatically logged using structured logging with Zap. Error conditions and important operations are logged with appropriate context.

    Note: Following ENV variables are required

    ```bash
    CLOUD_PROVIDER=GCP
    GCP_SERVICE_ACCOUNT_KEY_JSON={
    "type": "service_account",
    "project_id": "my-project",
    "private_key_id": "123abc456def789ghijklm",
    "private_key": "-----BEGIN PRIVATE KEY-----\nMIGT...",
    "client_email": "my-service-account@my-project.iam.gserviceaccount.com",
    "client_id": "12345678901234567890",
    "auth_uri": "https://accounts.google.com/o/oauth2/auth",
    "token_uri": "https://oauth2.googleapis.com/token",
    "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
    "client_x509_cert_url": "https://www.googleapis.com/robot/v1/metadata/x509/my-service-account%40my-project.iam.gserviceaccount.com"
    }


    Note that this JSON is for demonstration purposes only and should not be used as an actual service account key.

    ```

    OR

    ```bash
    CLOUD_PROVIDER=AWS
    AWS_ACCESS_KEY_ID=<access-key-id>
    AWS_SECRET_ACCESS_KEY=<secret-access-key>
    AWS_REGION=<region-name>
    ```

## Cloud Queue Service

1. Get the package

    ```golang
    go get github.com/multi-cloud-sdk/cloudservices/queueservice
    ```

2. Import package to file

    ```golang
    import queueservice "github.com/multi-cloud-sdk/cloudservices/queueservice"
    import config "github.com/multi-cloud-sdk/cloudservices/config"
    ```

3. Use the required functions

    ```golang

    // Set the cloud provider name from the env variable
    config.SetCloudProviderName()

    // SendMessage pushes a new message to SQS/Pubsub
    queueservice.NewQueue(ctx, topicName, subscriptionName, queueOptions).SendMessage(ctx, message, metaData)

    // ReceiveMessage receives a message from SQS/Pubsub
    queueservice.NewQueue(ctx, topicName, subscriptionName, queueOptions).ReceiveMessage()

    // DeleteMessage deletes a message from SQS/Pubsub
    queueservice.NewQueue(ctx, topicName, subscriptionName, queueOptions).DeleteMessage(ctx, message)

    // SendMessages sends a batch of messages to SQS/Pubsub
    queueservice.NewQueue(ctx, topicName, subscriptionName, queueOptions).SendMessages(ctx, messages)

    // ReceiveMessages receives a batch of messages from SQS/Pubsub
    queueservice.NewQueue(ctx, topicName, subscriptionName, queueOptions).ReceiveMessages(maxMessages)

    // DeleteMessages deletes a batch of messages from SQS/Pubsub
    queueservice.NewQueue(ctx, topicName, subscriptionName, queueOptions).DeleteMessages(ctx, messages)
    ```

    **Note:** All operations are automatically logged using structured logging with Zap. Error conditions and important operations are logged with appropriate context.

    Note: Following ENV variables are required

    #### Keyless access to GCP services with workload Identity

    ```bash
    CLOUD_PROVIDER=GCP
    ```

    OR

    #### Key based access to GCP services

    ```bash
    CLOUD_PROVIDER=GCP
    GCP_TOKEN_SOURCE=custom
    GCP_SERVICE_ACCOUNT_KEY_JSON={
    "type": "service_account",
    "project_id": "my-project",
    "private_key_id": "123abc456def789ghijklm",
    "private_key": "-----BEGIN PRIVATE KEY-----\nMIGT...",
    "client_email": "my-service-account@my-project.iam.gserviceaccount.com",
    "client_id": "12345678901234567890",
    "auth_uri": "https://accounts.google.com/o/oauth2/auth",
    "token_uri": "https://oauth2.googleapis.com/token",
    "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
    "client_x509_cert_url": "https://www.googleapis.com/robot/v1/metadata/x509/my-service-account%40my-project.iam.gserviceaccount.com"
    }


    Note that this JSON is for demonstration purposes only and should not be used as an actual service account key.

    ```

    OR

    #### Key based access to AWS services

    ```bash
    CLOUD_PROVIDER=AWS
    AWS_ACCESS_KEY_ID=<access-key-id>
    AWS_SECRET_ACCESS_KEY=<secret-access-key>
    AWS_REGION=<region-name>
    ```

## Cloud BigQuery Service

The bigqueryservice package provides utility for interacting with GCP BigQuery. To use this package, follow these steps:

1. Get the package

    ```golang
    go get github.com/multi-cloud-sdk/cloudservices/bigqueryservice
    ```

2. Import package to file

    ```golang
    import bigqueryservice "github.com/multi-cloud-sdk/cloudservices/bigqueryservice"
    ```

3. Use the required functions

    ```golang
    // Initialize BigQuery client
    bigqueryservice.NewClient(ctx, projectId)
    ```

    **Note:** All operations are automatically logged using structured logging with Zap. Error conditions and important operations are logged with appropriate context.

    Note: Following ENV variables are required

    ```bash
    GCP_TOKEN_SOURCE=custom
    GCP_PROJECT_ID=project-id
    GCP_SERVICE_ACCOUNT_KEY_JSON={
    "type": "service_account",
    "project_id": "my-project",
    "private_key_id": "123abc456def789ghijklm",
    "private_key": "-----BEGIN PRIVATE KEY-----\nMIGT...",
    "client_email": "my-service-account@my-project.iam.gserviceaccount.com",
    "client_id": "12345678901234567890",
    "auth_uri": "https://accounts.google.com/o/oauth2/auth",
    "token_uri": "https://oauth2.googleapis.com/token",
    "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
    "client_x509_cert_url": "https://www.googleapis.com/robot/v1/metadata/x509/my-service-account%40my-project.iam.gserviceaccount.com"
    }

    Note that this JSON is for demonstration purposes only and should not be used as an actual service account key.
    ```
