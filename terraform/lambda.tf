# ============================================================================
# LAMBDA FUNCTION CONFIGURATION (FIXED)
# ============================================================================
# Deploy de la función Lambda con Terraform.
#
# IMPORTANTE: AWS_REGION es una variable RESERVADA que Lambda proporciona
# automáticamente. NO debe configurarse manualmente.
#
# Variables de entorno automáticas en Lambda:
# - AWS_REGION
# - AWS_DEFAULT_REGION  
# - AWS_EXECUTION_ENV
# - AWS_LAMBDA_FUNCTION_NAME
# - AWS_LAMBDA_FUNCTION_VERSION
# - _HANDLER
# ============================================================================

# -----------------------------------------------------------------------------
# LAMBDA FUNCTION
# -----------------------------------------------------------------------------
resource "aws_lambda_function" "create_session" {
  filename         = "${path.module}/../build/lambda.zip"
  function_name    = "${var.project_name}-${var.environment}-create-session"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap" # Go custom runtime usa este nombre
  source_code_hash = filebase64sha256("${path.module}/../build/lambda.zip")
  runtime          = "provided.al2023" # Custom runtime para Go

  # Arquitectura: ARM64 (Graviton2 - más barato y eficiente)
  architectures = ["arm64"]

  # Configuración de recursos
  memory_size = 128  # MB - Go funciona bien con poco
  timeout     = 10   # Segundos - ajustar según necesidad

  # Variables de entorno
  # ⚠️ NO INCLUIR AWS_REGION - es variable reservada
  environment {
    variables = {
      DYNAMODB_TABLE_NAME = aws_dynamodb_table.auth_sessions.name
      ENVIRONMENT             = var.environment
      LOG_LEVEL               = "INFO"
    }
  }

  # Configuración de logs
  logging_config {
    log_format = "JSON"
    log_group  = aws_cloudwatch_log_group.lambda_logs.name
  }

  tags = merge(
    local.common_tags,
    {
      Name        = "Create Session Function"
      Description = "Creates authentication sessions in DynamoDB"
    }
  )

  # Lifecycle: Prevenir reemplazos innecesarios
  lifecycle {
    create_before_destroy = true
  }
}

# -----------------------------------------------------------------------------
# CLOUDWATCH LOG GROUP
# -----------------------------------------------------------------------------
resource "aws_cloudwatch_log_group" "lambda_logs" {
  name              = "/aws/lambda/${var.project_name}-${var.environment}-create-session"
  retention_in_days = var.environment == "prod" ? 30 : 7

  tags = merge(
    local.common_tags,
    {
      Name = "Lambda Logs - Create Session"
    }
  )
}

# -----------------------------------------------------------------------------
# LAMBDA ALIAS (Opcional - para versionado)
# -----------------------------------------------------------------------------
resource "aws_lambda_alias" "latest" {
  name             = "latest"
  description      = "Latest version of create session function"
  function_name    = aws_lambda_function.create_session.function_name
  function_version = "$LATEST"
}

# ============================================================================
# OUTPUTS
# ============================================================================

output "lambda_function_name" {
  description = "Nombre de la función Lambda"
  value       = aws_lambda_function.create_session.function_name
}

output "lambda_function_arn" {
  description = "ARN de la función Lambda"
  value       = aws_lambda_function.create_session.arn
}

output "lambda_function_invoke_arn" {
  description = "ARN para invocar la función (usado por API Gateway)"
  value       = aws_lambda_function.create_session.invoke_arn
}

output "lambda_log_group" {
  description = "Log group de CloudWatch"
  value       = aws_cloudwatch_log_group.lambda_logs.name
}

# ============================================================================
# CÓMO ACCEDER A AWS_REGION EN TU CÓDIGO GO
# ============================================================================
#
# Lambda proporciona AWS_REGION automáticamente:
#
# package main
#
# import (
#     "os"
#     "context"
#     "github.com/aws/aws-sdk-go-v2/config"
# )
#
# func main() {
#     // Método 1: Leer directamente
#     region := os.Getenv("AWS_REGION")
#     
#     // Método 2: AWS SDK lo detecta automáticamente
#     cfg, _ := config.LoadDefaultConfig(context.TODO())
#     // cfg.Region ya tiene el valor correcto
# }
#
# ============================================================================

# ============================================================================
# VARIABLES DE ENTORNO DISPONIBLES EN LAMBDA (Automáticas)
# ============================================================================
#
# AWS proporciona estas variables automáticamente:
#
# AWS_REGION                    - Región de la Lambda (ej: us-east-1)
# AWS_DEFAULT_REGION            - Igual que AWS_REGION
# AWS_EXECUTION_ENV             - Runtime de Lambda
# AWS_LAMBDA_FUNCTION_NAME      - Nombre de la función
# AWS_LAMBDA_FUNCTION_VERSION   - Versión ($LATEST o número)
# AWS_LAMBDA_FUNCTION_MEMORY_SIZE - Memoria en MB
# AWS_LAMBDA_LOG_GROUP_NAME     - Nombre del log group
# AWS_LAMBDA_LOG_STREAM_NAME    - Nombre del log stream
# _HANDLER                      - Handler configurado
# LAMBDA_TASK_ROOT              - Path del código
# LAMBDA_RUNTIME_DIR            - Path del runtime
#
# NO NECESITAS configurar ninguna de estas.
#
# ============================================================================
