variable "name" {
  type = string
}

variable "resource_group_name" {
  type = string
}

variable "sku_name" {
  type    = string
  default = "Standard_AzureFrontDoor"
}

variable "origin_host" {
  type        = string
  description = "Public hostname for the packager origin (AKS ingress/LB). Set after first deploy."
}

variable "origin_path" {
  type    = string
  default = "/live"
}

variable "tags" {
  type    = map(string)
  default = {}
}
