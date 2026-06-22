output "account_name" {
  value = azurerm_storage_account.this.name
}

output "account_id" {
  value = azurerm_storage_account.this.id
}

output "primary_blob_endpoint" {
  value = azurerm_storage_account.this.primary_blob_endpoint
}

output "primary_file_endpoint" {
  value = azurerm_storage_account.this.primary_file_endpoint
}

output "hls_container_name" {
  value = azurerm_storage_container.hls.name
}

output "file_share_name" {
  value = azurerm_storage_share.hls.name
}

output "primary_access_key" {
  value     = azurerm_storage_account.this.primary_access_key
  sensitive = true
}
