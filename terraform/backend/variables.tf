
# ============================================================================
# VARIABLES - Backend Configuration
# ============================================================================

variable "aws_region" {
  description = "AWS region donde crear el backend"
  type        = string
  default     = "us-east-1"
  
  validation {
    condition     = can(regex("^[a-z]{2}-[a-z]+-[0-9]$", var.aws_region))
    error_message = "La región debe tener formato válido (ej: us-east-1, eu-west-1)."
  }
}

variable "project_name" {
  description = "Nombre del proyecto (usado para naming de recursos)"
  type        = string
  default     = "go-hexagonal-auth"
  
  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.project_name))
    error_message = "El nombre del proyecto solo puede contener minúsculas, números y guiones."
  }
}

variable "aws_account_id" {
  description = "AWS Account ID (para naming único del bucket S3)"
  type        = string
  
  validation {
    condition     = can(regex("^[0-9]{12}$", var.aws_account_id))
    error_message = "El Account ID debe ser un número de 12 dígitos."
  }
}
