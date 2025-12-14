
# ============================================================================
# OUTPUTS - Backend Configuration
# ============================================================================

output "s3_bucket_name" {
  description = "Nombre del bucket S3 para el Terraform state"
  value       = aws_s3_bucket.terraform_state.id
}

output "s3_bucket_arn" {
  description = "ARN del bucket S3"
  value       = aws_s3_bucket.terraform_state.arn
}

output "dynamodb_table_name" {
  description = "Nombre de la tabla DynamoDB para locks"
  value       = aws_dynamodb_table.terraform_locks.name
}

output "dynamodb_table_arn" {
  description = "ARN de la tabla DynamoDB"
  value       = aws_dynamodb_table.terraform_locks.arn
}

output "region" {
  description = "Región donde se creó el backend"
  value       = var.aws_region
}

# ============================================================================
# BACKEND CONFIGURATION TEMPLATE
# ============================================================================
# Este output te proporciona la configuración exacta para copiar a backend.tf
output "backend_config" {
  description = "Configuración del backend para usar en terraform/backend.tf"
  value = <<-EOT
  
  ╔════════════════════════════════════════════════════════════════════════╗
  ║  CONFIGURACIÓN DEL BACKEND - Copiar a terraform/backend.tf            ║
  ╚════════════════════════════════════════════════════════════════════════╝
  
  terraform {
    backend "s3" {
      bucket         = "${aws_s3_bucket.terraform_state.id}"
      key            = "terraform.tfstate"
      region         = "${var.aws_region}"
      dynamodb_table = "${aws_dynamodb_table.terraform_locks.name}"
      encrypt        = true
    }
  }
  
  ╔════════════════════════════════════════════════════════════════════════╗
  ║  RECURSOS CREADOS                                                      ║
  ╚════════════════════════════════════════════════════════════════════════╝
  
  S3 Bucket:     ${aws_s3_bucket.terraform_state.id}
  DynamoDB:      ${aws_dynamodb_table.terraform_locks.name}
  Region:        ${var.aws_region}
  
  Estado:        ✅ Backend listo para uso
  Siguiente:     Migrar state local → remote backend
  
  EOT
}
