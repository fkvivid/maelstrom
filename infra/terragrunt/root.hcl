locals {
  backend_resource_group_name  = "maelstrom-tfstate-rg"
  backend_storage_account_name = "maelstromtfstate"
  backend_container_name       = "tfstate"
}

remote_state {
  backend = "azurerm"
  config = {
    resource_group_name  = local.backend_resource_group_name
    storage_account_name = local.backend_storage_account_name
    container_name       = local.backend_container_name
    key                  = "${path_relative_to_include()}/terraform.tfstate"
  }
  generate = {
    path      = "backend.tf"
    if_exists = "overwrite_terragrunt"
  }
}
