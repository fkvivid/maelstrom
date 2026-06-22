# Copy to terraform.tfvars and edit.
# Terragrunt loads this file automatically from this directory.

project     = "maelstrom"
environment = "dev"
location    = "eastus"

aks_node_count = 2
aks_vm_size    = "Standard_D4s_v7"

enable_frontdoor      = false
frontdoor_origin_host = "stream.vividtemka.com"
