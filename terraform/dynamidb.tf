
# ============================================================================
# DYNAMODB TABLE - Auth Sessions
# ============================================================================
# Tabla para almacenar sesiones de autenticación.
# 
# Características:
# - Pay-per-request billing (solo pagas por operaciones)
# - TTL habilitado (auto-elimina sesiones expiradas)
# - Partition key: session_id (UUID único por sesión)
# ============================================================================

resource "aws_dynamodb_table" "auth_sessions" {
  name         = "${var.project_name}-${var.environment}-sessions"
  billing_mode = "PAY_PER_REQUEST"  # On-demand, escala automáticamente
  hash_key     = "session_id"       # Partition key (clave primaria)

  # Definición de atributos (solo los que son keys)
  attribute {
    name = "session_id"
    type = "S"  # String (UUID v4)
  }

  # TTL: DynamoDB borrará automáticamente sesiones expiradas (gratis)
  ttl {
    attribute_name = "expires_at"  # Unix timestamp
    enabled        = true
  }

  # Point-in-time recovery (backup continuo)
  # Costo: ~$0.20/GB/mes - Deshabilitado por defecto para dev
  point_in_time_recovery {
    enabled = var.environment == "prod" ? true : false
  }

  # Server-side encryption (gratis, habilitada por defecto)
  server_side_encryption {
    enabled = true
  }

  tags = merge(
    local.common_tags,
    {
      Name        = "Auth Sessions Table"
      Description = "Stores user authentication sessions with auto-expiration"
    }
  )
}

# ============================================================================
# OUTPUTS
# ============================================================================

output "dynamodb_table_name" {
  description = "Nombre de la tabla DynamoDB (usar en código Go)"
  value       = aws_dynamodb_table.auth_sessions.name
}

output "dynamodb_table_arn" {
  description = "ARN de la tabla DynamoDB"
  value       = aws_dynamodb_table.auth_sessions.arn
}

output "dynamodb_table_stream_arn" {
  description = "ARN del stream de la tabla (si está habilitado)"
  value       = try(aws_dynamodb_table.auth_sessions.stream_arn, "")
}
