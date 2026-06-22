variable "project" {
  type    = string
  default = "maelstrom"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "location" {
  type    = string
  default = "eastus"
}

variable "acr_sku" {
  type    = string
  default = "Basic"
}

variable "aks_node_count" {
  type    = number
  default = 2
}

variable "aks_vm_size" {
  type    = string
  default = "Standard_D4s_v7"
}

variable "kubernetes_version" {
  type    = string
  default = null
}

variable "enable_frontdoor" {
  type        = bool
  default     = false
  description = "Enable after ingress hostname is known."
}

variable "frontdoor_origin_host" {
  type        = string
  default     = "example.com"
  description = "Public ingress hostname (e.g. app.yourdomain.com)."
}

variable "tags" {
  type    = map(string)
  default = {}
}
