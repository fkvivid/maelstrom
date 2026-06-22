output "resource_group_name" {
  value = module.resource_group.name
}

output "acr_login_server" {
  value = module.acr.login_server
}

output "acr_name" {
  value = module.acr.name
}

output "aks_name" {
  value = module.aks.name
}

output "storage_account_name" {
  value = module.storage.account_name
}

output "storage_file_share_name" {
  value = module.storage.file_share_name
}

output "storage_primary_access_key" {
  value     = module.storage.primary_access_key
  sensitive = true
}

output "frontdoor_endpoint_hostname" {
  value = var.enable_frontdoor ? module.frontdoor[0].endpoint_hostname : null
}
