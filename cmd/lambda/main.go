package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/edgar-macias-se/auth-service/internal/adapters/repository"
	"github.com/edgar-macias-se/auth-service/internal/core/domain"
)

// ============================================================================
// LAMBDA HANDLER - CREATE SESSION
// ============================================================================
// Esta Lambda function crea sesiones de autenticación en DynamoDB.
//
// Input: API Gateway Proxy Request con body JSON:
//   {
//     "user_id": "user-123",
//     "ttl_hours": 24  // opcional, default 24
//   }
//
// Output: API Gateway Proxy Response:
//   {
//     "statusCode": 200,
//     "body": "{\"session_id\": \"...\", \"expires_at\": \"...\"}"
//   }

// Global variables (initialized once, reused across invocations)
var (
	sessionRepo *repository.DynamoDBSessionRepository
	tableName   string
)

// CreateSessionRequest representa el body del request
type CreateSessionRequest struct {
	UserID   string `json:"user_id"`
	TTLHours int    `json:"ttl_hours,omitempty"` // Opcional, default 24
}

// CreateSessionResponse representa la respuesta exitosa
type CreateSessionResponse struct {
	SessionID string `json:"session_id"`
	UserID    string `json:"user_id"`
	ExpiresAt string `json:"expires_at"`
}

// init se ejecuta UNA VEZ cuando Lambda inicializa el container
// Aquí inicializamos conexiones, clientes, etc.
func init() {
	// Leer variable de entorno con nombre de la tabla
	tableName = os.Getenv("DYNAMODB_TABLE_NAME")
	if tableName == "" {
		panic("DYNAMODB_TABLE_NAME environment variable is required")
	}

	// Crear cliente de DynamoDB
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Sprintf("failed to load AWS config: %v", err))
	}

	dynamoClient := dynamodb.NewFromConfig(cfg)

	// Inicializar repository
	sessionRepo = repository.NewDynamoDBSessionRepository(dynamoClient, tableName)

	fmt.Println("Lambda initialized successfully")
	fmt.Printf("Table: %s\n", tableName)
}

// ============================================================================
// HANDLER FUNCTION
// ============================================================================

// handler es la función principal que Lambda ejecuta
func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	fmt.Printf("Received request: %s %s\n", request.HTTPMethod, request.Path)

	// 1. Parsear el body del request
	var req CreateSessionRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return errorResponse(400, "Invalid request body")
	}

	// 2. Validar campos requeridos
	if req.UserID == "" {
		return errorResponse(400, "user_id is required")
	}

	// 3. Default TTL a 24 horas si no se especifica
	if req.TTLHours == 0 {
		req.TTLHours = 24
	}

	// 4. Crear sesión en el dominio
	session := domain.NewSession(req.UserID, req.TTLHours)

	// 5. Guardar en DynamoDB
	if err := sessionRepo.Create(ctx, session); err != nil {
		fmt.Printf("Error creating session: %v\n", err)
		return errorResponse(500, "Failed to create session")
	}

	// 6. Preparar respuesta
	response := CreateSessionResponse{
		SessionID: session.SessionID,
		UserID:    session.UserID,
		ExpiresAt: session.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	responseBody, _ := json.Marshal(response)

	fmt.Printf("Session created: %s\n", session.SessionID)

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(responseBody),
	}, nil
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// errorResponse crea una respuesta de error estándar
func errorResponse(statusCode int, message string) (events.APIGatewayProxyResponse, error) {
	errorBody := map[string]string{
		"error": message,
	}
	body, _ := json.Marshal(errorBody)

	return events.APIGatewayProxyResponse{
		StatusCode: statusCode,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(body),
	}, nil
}

// ============================================================================
// MAIN - Entry point
// ============================================================================

func main() {
	// Iniciar el runtime de Lambda
	lambda.Start(handler)
}
