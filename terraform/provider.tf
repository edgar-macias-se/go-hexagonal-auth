
# ============================================================================
# TERRAFORM & PROVIDER CONFIGURATION
# ============================================================================
# Configuración del backend remoto (S3 + DynamoDB) y provider de AWS.
#
# IMPORTANTE: El backend.tf ya fue creado en el Módulo 1.
# Este archivo solo contiene la configuración del provider.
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
# AWS PROVIDER
# ============================================================================
provider "aws" {
  region = var.aws_region
  
  # Tags que se aplican automáticamente a TODOS los recursos
  default_tags {
    tags = local.common_tags
  }
}
