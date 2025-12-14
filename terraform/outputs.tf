
# ============================================================================
# OUTPUTS PRINCIPALES
# ============================================================================
# Estos outputs consolidan información importante de todos los módulos.
# Se muestran después de terraform apply.
# ============================================================================

# -----------------------------------------------------------------------------
# IAM Resources
# -----------------------------------------------------------------------------
output "lambda_execution_role_arn" {
  description = "ARN del rol de ejecución de Lambda"
  value       = aws_iam_role.lambda_execution.arn
}

output "lambda_execution_role_name" {
  description = "Nombre del rol de ejecución de Lambda"
  value       = aws_iam_role.lambda_execution.name
}

# -----------------------------------------------------------------------------
# DynamoDB Resources
# -----------------------------------------------------------------------------
output "sessions_table_name" {
  description = "Nombre de la tabla de sesiones (usar en código Go)"
  value       = aws_dynamodb_table.auth_sessions.name
}

output "sessions_table_arn" {
  description = "ARN de la tabla de sesiones"
  value       = aws_dynamodb_table.auth_sessions.arn
}

# -----------------------------------------------------------------------------
# Configuration Summary
# -----------------------------------------------------------------------------
output "configuration_summary" {
  description = "Resumen de la configuración creada"
  value = {
    project     = var.project_name
    environment = var.environment
    region      = var.aws_region
    resources = {
      iam_role        = aws_iam_role.lambda_execution.name
      dynamodb_table  = aws_dynamodb_table.auth_sessions.name
      iam_policies    = 2  # DynamoDB + Logging
    }
  }
}

# -----------------------------------------------------------------------------
# Environment Variables for Go Application
# -----------------------------------------------------------------------------
output "go_app_env_vars" {
  description = "Variables de entorno para tu aplicación Go"
  value = {
    AWS_REGION              = var.aws_region
    DYNAMODB_TABLE_SESSIONS = aws_dynamodb_table.auth_sessions.name
    ENVIRONMENT             = var.environment
  }
}
