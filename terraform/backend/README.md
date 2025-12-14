# 🏗️ Terraform Backend Setup

Este directorio contiene la configuración para crear el **Remote Backend** de Terraform (S3 + DynamoDB).

## 📋 ¿Qué hace este código?

Crea dos recursos en AWS:

1. **S3 Bucket** → Almacena el archivo `terraform.tfstate`
   - Versionado habilitado (rollback si algo falla)
   - Encriptado con AES-256
   - Bloqueado contra acceso público

2. **DynamoDB Table** → Implementa locking
   - Previene modificaciones concurrentes
   - Solo pagas por uso (~$0 en la práctica)

## 🚀 Ejecución (Solo una vez)

### Paso 1: Obtener tu Account ID

```bash
aws sts get-caller-identity --query Account --output text
```

Guarda este número de 12 dígitos.

### Paso 2: Exportar variables de entorno

```bash
# Reemplaza 123456789012 con tu Account ID real
export TF_VAR_aws_account_id="123456789012"
export TF_VAR_aws_region="us-east-1"
export TF_VAR_project_name="go-hexagonal-auth"

# Verificar
echo $TF_VAR_aws_account_id
```

### Paso 3: Inicializar Terraform

```bash
cd terraform/backend
terraform init
```

**Output esperado:**

```
Initializing the backend...
Initializing provider plugins...
- Finding hashicorp/aws versions matching "~> 5.0"...
- Installing hashicorp/aws v5.x.x...

Terraform has been successfully initialized!
```

### Paso 4: Ver el plan (antes de crear)

```bash
terraform plan
```

**Deberías ver:**

- `Plan: 5 to add, 0 to change, 0 to destroy`
- Detalles de S3 bucket y DynamoDB table

### Paso 5: Crear los recursos

```bash
terraform apply
```

- Revisa el output
- Escribe `yes` cuando pregunte
- Espera ~30 segundos

**Output esperado:**

```
Apply complete! Resources: 5 added, 0 changed, 0 destroyed.

Outputs:

backend_config = <<EOT
  [Configuración del backend para copiar]
EOT

s3_bucket_name = "go-hexagonal-auth-terraform-state-123456789012"
dynamodb_table_name = "go-hexagonal-auth-terraform-locks"
```

### Paso 6: Guardar los outputs

```bash
terraform output -raw backend_config > ../backend-config.txt
```

Este archivo contiene la configuración que usarás en el próximo paso.

## ⚠️ IMPORTANTE

**State Local (temporal):**

- El archivo `terraform.tfstate` se creó en este directorio
- Después del Paso 6, lo migraremos al backend remoto
- **NO hacer commit de `terraform.tfstate`** (ya está en `.gitignore`)

## 🔄 Próximos pasos

Una vez completados estos pasos:

1. Ir a `../` (directorio `terraform/`)
2. Crear `backend.tf` con la configuración del output
3. Ejecutar `terraform init -migrate-state`
4. El state local se moverá a S3
5. Borrar `terraform/backend/terraform.tfstate` (ya no se necesita)

## 🧹 Limpieza (Solo si quieres destruir todo)

**⚠️ ADVERTENCIA:** Esto borrará el backend. Solo hazlo si estás seguro.

1. Primero, quita la protección:

   ```bash
   # Editar main.tf y comentar todos los bloques lifecycle { prevent_destroy = true }
   ```

2. Luego:
   ```bash
   terraform destroy
   ```

## 📚 Recursos Creados

| Recurso         | Tipo                                                 | Propósito            |
| --------------- | ---------------------------------------------------- | -------------------- |
| S3 Bucket       | `aws_s3_bucket`                                      | Almacenar state      |
| S3 Versioning   | `aws_s3_bucket_versioning`                           | Historial de cambios |
| S3 Encryption   | `aws_s3_bucket_server_side_encryption_configuration` | Seguridad            |
| S3 Public Block | `aws_s3_bucket_public_access_block`                  | Prevenir exposición  |
| DynamoDB Table  | `aws_dynamodb_table`                                 | Locking mechanism    |

## 💰 Costos Estimados

- **S3 Bucket:** ~$0.023/GB/mes (el state file es <1MB = $0.00)
- **DynamoDB:** Pay-per-request (~$0.00 con uso bajo)
- **Total mensual:** < $0.01 USD

## 🔐 Seguridad

✅ State file encriptado en S3  
✅ Bucket privado (no accesible desde internet)  
✅ Versionado habilitado (recuperación ante errores)  
✅ Account ID no hardcodeado (pasado por variable)
