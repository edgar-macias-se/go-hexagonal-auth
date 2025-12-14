terraform {
  backend "s3" {
    # REEMPLAZA con tu bucket real
    bucket = "go-hexagonal-auth-terraform-state-270673621636" 
    
    key = "terraform.tfstate"
    
    # REEMPLAZA con tu región (probablemente us-east-1)
    region = "us-east-1"
    
    # REEMPLAZA con tu tabla DynamoDB
    dynamodb_table = "go-hexagonal-auth-terraform-locks"
    
    encrypt = true
  }
}
