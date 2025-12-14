
# ============================================================================
# IAM ROLE - Lambda Execution Role
# ============================================================================
# Este rol será asumido por las funciones Lambda del proyecto.
# Implementa el principio de "Least Privilege" (mínimo privilegio).
#
# Trust Relationship: Solo Lambda puede asumir este rol.
# Permissions: DynamoDB access + CloudWatch Logs
# ============================================================================

# -----------------------------------------------------------------------------
# IAM ROLE
# -----------------------------------------------------------------------------
resource "aws_iam_role" "lambda_execution" {
  name        = "${var.project_name}-${var.environment}-lambda-role"
  description = "Execution role for ${var.project_name} Lambda functions"

  # Trust Relationship: Define QUIÉN puede asumir este rol
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Service = "lambda.amazonaws.com"  # Solo Lambda
        }
        Action = "sts:AssumeRole"
      }
    ]
  })

  # Tiempo máximo de sesión (1 hora por defecto)
  max_session_duration = 3600

  tags = merge(
    local.common_tags,
    {
      Name = "Lambda Execution Role"
    }
  )
}

# ============================================================================
# IAM POLICY - DynamoDB Access (Least Privilege)
# ============================================================================
# Permite SOLO operaciones de lectura/escritura en la tabla de sesiones.
# NO permite: DeleteTable, CreateTable, modificar estructura, etc.
# ============================================================================

resource "aws_iam_policy" "lambda_dynamodb" {
  name        = "${var.project_name}-${var.environment}-lambda-dynamodb"
  description = "Allows Lambda to read/write auth sessions table"
  path        = "/"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid    = "DynamoDBTableAccess"
        Effect = "Allow"
        Action = [
          "dynamodb:GetItem",      # Leer un item por clave primaria
          "dynamodb:PutItem",      # Crear/reemplazar un item
          "dynamodb:UpdateItem",   # Actualizar atributos específicos
          "dynamodb:DeleteItem",   # Borrar un item
          "dynamodb:Query",        # Query con partition key
          "dynamodb:Scan",         # Scan (evitar en producción si es posible)
          "dynamodb:BatchGetItem", # Leer múltiples items
          "dynamodb:BatchWriteItem" # Escribir múltiples items
        ]
        # CRÍTICO: Solo esta tabla específica
        Resource = [
          aws_dynamodb_table.auth_sessions.arn,
          # Permite queries en índices secundarios (si los agregas después)
          "${aws_dynamodb_table.auth_sessions.arn}/index/*"
        ]
      }
    ]
  })

  tags = merge(
    local.common_tags,
    {
      Name = "Lambda DynamoDB Policy"
    }
  )
}

# ============================================================================
# IAM POLICY - CloudWatch Logs
# ============================================================================
# Permite a Lambda escribir logs para debugging.
# Scope limitado a log groups del proyecto.
# ============================================================================

resource "aws_iam_policy" "lambda_logging" {
  name        = "${var.project_name}-${var.environment}-lambda-logging"
  description = "Allows Lambda to write logs to CloudWatch"
  path        = "/"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid    = "CloudWatchLogsAccess"
        Effect = "Allow"
        Action = [
          "logs:CreateLogGroup",   # Crear grupo de logs
          "logs:CreateLogStream",  # Crear stream dentro del grupo
          "logs:PutLogEvents"      # Escribir eventos de log
        ]
        # IMPORTANTE: Solo logs de Lambda con prefix del proyecto
        Resource = [
          "arn:aws:logs:${var.aws_region}:${var.aws_account_id}:log-group:/aws/lambda/${var.project_name}-*",
          "arn:aws:logs:${var.aws_region}:${var.aws_account_id}:log-group:/aws/lambda/${var.project_name}-*:*"
        ]
      }
    ]
  })

  tags = merge(
    local.common_tags,
    {
      Name = "Lambda Logging Policy"
    }
  )
}

# ============================================================================
# IAM POLICY ATTACHMENTS - Asociar políticas al rol
# ============================================================================
# Estas asociaciones "pegan" las policies al rol.
# Sin estos attachments, el rol existe pero no tiene permisos.
# ============================================================================

# Attach DynamoDB policy al rol
resource "aws_iam_role_policy_attachment" "lambda_dynamodb" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.lambda_dynamodb.arn
}

# Attach Logging policy al rol
resource "aws_iam_role_policy_attachment" "lambda_logging" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.lambda_logging.arn
}

# ============================================================================
# OUTPUTS
# ============================================================================

output "lambda_role_arn" {
  description = "ARN del rol de Lambda (usar al crear la función Lambda)"
  value       = aws_iam_role.lambda_execution.arn
}

output "lambda_role_name" {
  description = "Nombre del rol de Lambda"
  value       = aws_iam_role.lambda_execution.name
}

output "lambda_dynamodb_policy_arn" {
  description = "ARN de la policy de DynamoDB"
  value       = aws_iam_policy.lambda_dynamodb.arn
}

output "lambda_logging_policy_arn" {
  description = "ARN de la policy de Logging"
  value       = aws_iam_policy.lambda_logging.arn
}
