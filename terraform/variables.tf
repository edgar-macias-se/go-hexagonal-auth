
# ============================================================================
# GLOBAL VARIABLES
# ============================================================================
# Variables compartidas por todos los recursos del proyecto.
# Estas variables permiten crear múltiples ambientes (dev, staging, prod)
# con el mismo código.
# ============================================================================

variable "aws_region" {
  description = "AWS region donde crear todos los recursos"
  type        = string
  default     = "us-east-1"
  
  validation {
    condition     = can(regex("^[a-z]{2}-[a-z]+-[0-9]$", var.aws_region))
    error_message = "La región debe tener formato válido (ej: us-east-1, eu-west-1)."
  }
}

variable "project_name" {
  description = "Nombre del proyecto (usado para prefijos de recursos)"
  type        = string
  default     = "go-hexagonal-auth"
  
  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.project_name))
    error_message = "El nombre del proyecto solo puede contener minúsculas, números y guiones."
  }
}

variable "environment" {
  description = "Ambiente de deployment (dev, staging, prod)"
  type        = string
  default     = "dev"
  
  validation {
    condition     = contains(["dev", "staging", "prod"], var.environment)
    error_message = "El ambiente debe ser: dev, staging o prod."
  }
}

variable "aws_account_id" {
  description = "AWS Account ID (requerido para ARNs específicos)"
  type        = string
  
  validation {
    condition     = can(regex("^[0-9]{12}$", var.aws_account_id))
    error_message = "El Account ID debe ser un número de 12 dígitos."
  }
}

# ============================================================================
# TAGS COMUNES
# ============================================================================
# Estos tags se aplican a todos los recursos para:
# - Organización
# - Control de costos
# - Auditoría
# ============================================================================

locals {
  common_tags = {
    Project     = var.project_name
    Environment = var.environment
    ManagedBy   = "Terraform"
    Repository  = "go-hexagonal-auth"
  }
}
