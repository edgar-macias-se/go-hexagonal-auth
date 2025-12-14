
# ============================================================================
# REMOTE BACKEND INFRASTRUCTURE
# ============================================================================
# Propósito: Crear S3 bucket y DynamoDB table para almacenar el Terraform state
# de forma segura, versionada y con locking.
#
# IMPORTANTE: Este archivo se ejecuta UNA VEZ con state LOCAL.
# Después, migramos el state al backend remoto que acabamos de crear.
# ============================================================================

terraform {
  required_version = ">= 1.6.0"
  
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

# ============================================================================
# PROVIDER CONFIGURATION
# ============================================================================
provider "aws" {
  region = var.aws_region
  
  # Tags que se aplicarán automáticamente a TODOS los recursos
  default_tags {
    tags = {
      ManagedBy   = "Terraform"
      Project     = var.project_name
      Environment = "backend"
      Purpose     = "TerraformStateStorage"
    }
  }
}

# ============================================================================
# S3 BUCKET - Almacenamiento del State
# ============================================================================
resource "aws_s3_bucket" "terraform_state" {
  # Nombre único globalmente: proyecto-terraform-state-accountid
  bucket = "${var.project_name}-terraform-state-${var.aws_account_id}"
  
  # Previene destrucción accidental del bucket
  lifecycle {
    prevent_destroy = true
  }
  
  tags = {
    Name        = "Terraform State Bucket"
    Description = "Stores Terraform state files with versioning and encryption"
  }
}

# ============================================================================
# S3 VERSIONING - Historial de Cambios
# ============================================================================
resource "aws_s3_bucket_versioning" "terraform_state" {
  bucket = aws_s3_bucket.terraform_state.id
  
  versioning_configuration {
    status = "Enabled"
  }
}

# ============================================================================
# S3 ENCRYPTION - Seguridad en Reposo
# ============================================================================
resource "aws_s3_bucket_server_side_encryption_configuration" "terraform_state" {
  bucket = aws_s3_bucket.terraform_state.id

  rule {
    apply_server_side_encryption_by_default {
      # AES-256: Encriptación estándar de AWS
      sse_algorithm = "AES256"
    }
  }
}

# ============================================================================
# S3 PUBLIC ACCESS BLOCK - Prevenir Exposición Accidental
# ============================================================================
resource "aws_s3_bucket_public_access_block" "terraform_state" {
  bucket = aws_s3_bucket.terraform_state.id

  # Todas las opciones en true = Máxima protección
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# ============================================================================
# DYNAMODB TABLE - Locking Mechanism
# ============================================================================
resource "aws_dynamodb_table" "terraform_locks" {
  name         = "${var.project_name}-terraform-locks"
  billing_mode = "PAY_PER_REQUEST"  # Solo pagas por uso (~$0 en práctica)
  hash_key     = "LockID"

  # Atributo requerido por Terraform para el locking
  attribute {
    name = "LockID"
    type = "S"  # String
  }
  
  # Previene destrucción accidental de la tabla
  lifecycle {
    prevent_destroy = true
  }
  
  tags = {
    Name        = "Terraform State Locks"
    Description = "Prevents concurrent Terraform operations"
  }
}
