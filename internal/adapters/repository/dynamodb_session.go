package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/edgar-macias-se/auth-service/internal/core/ports"

	"github.com/edgar-macias-se/auth-service/internal/core/domain"
)

// ============================================================================
// DYNAMODB SESSION REPOSITORY (ADAPTER)
// ============================================================================
// Esta es la implementación concreta del SessionRepository para DynamoDB.
// Es un "adapter" en arquitectura hexagonal: adapta DynamoDB a nuestro dominio.

// DynamoDBSessionRepository implementa SessionRepository usando DynamoDB
type DynamoDBSessionRepository struct {
	client    *dynamodb.Client
	tableName string
}

// Verificar que implementa la interfaz (compile-time check)
var _ ports.SessionRepository = (*DynamoDBSessionRepository)(nil)

// NewDynamoDBSessionRepository crea un nuevo repositorio de sesiones
func NewDynamoDBSessionRepository(client *dynamodb.Client, tableName string) *DynamoDBSessionRepository {
	return &DynamoDBSessionRepository{
		client:    client,
		tableName: tableName,
	}
}

// ============================================================================
// CREATE - Guardar sesión en DynamoDB
// ============================================================================

// Create guarda una nueva sesión en DynamoDB
func (r *DynamoDBSessionRepository) Create(ctx context.Context, session *domain.Session) error {
	// Convertir el modelo de dominio a formato DynamoDB
	item := map[string]types.AttributeValue{
		"session_id": &types.AttributeValueMemberS{Value: session.SessionID},
		"user_id":    &types.AttributeValueMemberS{Value: session.UserID},
		"created_at": &types.AttributeValueMemberS{Value: session.CreatedAt.Format(time.RFC3339)},
		"expires_at": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", session.ExpiresAtUnix())},
	}

	// Agregar data si existe
	if session.Data != "" {
		item["data"] = &types.AttributeValueMemberS{Value: session.Data}
	}

	// PutItem en DynamoDB
	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})

	if err != nil {
		return fmt.Errorf("failed to create session in DynamoDB: %w", err)
	}

	return nil
}

// ============================================================================
// GET BY ID - Obtener sesión por ID
// ============================================================================

// GetByID obtiene una sesión por su ID
func (r *DynamoDBSessionRepository) GetByID(ctx context.Context, sessionID string) (*domain.Session, error) {
	// GetItem de DynamoDB
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"session_id": &types.AttributeValueMemberS{Value: sessionID},
		},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to get session from DynamoDB: %w", err)
	}

	// Si no existe el item
	if result.Item == nil {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	// Convertir de DynamoDB a modelo de dominio
	session, err := itemToSession(result.Item)
	if err != nil {
		return nil, fmt.Errorf("failed to parse session: %w", err)
	}

	return session, nil
}

// ============================================================================
// DELETE - Eliminar sesión
// ============================================================================

// Delete elimina una sesión por su ID
func (r *DynamoDBSessionRepository) Delete(ctx context.Context, sessionID string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"session_id": &types.AttributeValueMemberS{Value: sessionID},
		},
	})

	if err != nil {
		return fmt.Errorf("failed to delete session from DynamoDB: %w", err)
	}

	return nil
}

// ============================================================================
// GET BY USER ID - Obtener sesiones de un usuario
// ============================================================================

// GetByUserID obtiene todas las sesiones de un usuario
// NOTA: Requiere un GSI (Global Secondary Index) en DynamoDB con user_id como partition key
// Por ahora retornamos error indicando que no está implementado
func (r *DynamoDBSessionRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Session, error) {
	// TODO: Implementar con Query usando GSI cuando lo agregues en Terraform
	// Por ahora, no está implementado
	return nil, fmt.Errorf("GetByUserID not implemented yet - requires GSI on user_id")
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// itemToSession convierte un item de DynamoDB a Session del dominio
func itemToSession(item map[string]types.AttributeValue) (*domain.Session, error) {
	session := &domain.Session{}

	// Unmarshal usando el helper de AWS SDK
	err := attributevalue.UnmarshalMap(item, session)
	if err != nil {
		return nil, err
	}

	// Parsear created_at (viene como string RFC3339)
	if createdAtAttr, ok := item["created_at"].(*types.AttributeValueMemberS); ok {
		createdAt, err := time.Parse(time.RFC3339, createdAtAttr.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to parse created_at: %w", err)
		}
		session.CreatedAt = createdAt
	}

	// Parsear expires_at (viene como Unix timestamp en string)
	if expiresAtAttr, ok := item["expires_at"].(*types.AttributeValueMemberN); ok {
		var expiresAtUnix int64
		fmt.Sscanf(expiresAtAttr.Value, "%d", &expiresAtUnix)
		session.ExpiresAt = time.Unix(expiresAtUnix, 0)
	}

	return session, nil
}
