terraform {
  required_providers {
    dnskitchen = {
      source = "gmcintire/dnskitchen"
    }
  }
}

# Reads the key from DNSKITCHEN_API_KEY when api_key is not set.
provider "dnskitchen" {
  api_key = var.dnskitchen_api_key
}

variable "dnskitchen_api_key" {
  type      = string
  sensitive = true
}
