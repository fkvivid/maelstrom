locals {
  prefix = "${var.project}-${var.environment}"
  tags = merge(
    {
      project     = var.project
      environment = var.environment
      managed_by  = "terraform"
    },
    var.tags,
  )
}

module "resource_group" {
  source = "../../modules/resource-group"

  name     = "${local.prefix}-rg"
  location = var.location
  tags     = local.tags
}

module "acr" {
  source = "../../modules/acr"

  name                = replace("${local.prefix}acr", "-", "")
  resource_group_name = module.resource_group.name
  location            = module.resource_group.location
  sku                 = var.acr_sku
  tags                = local.tags
}

module "storage" {
  source = "../../modules/storage"

  name                = replace("${local.prefix}st", "-", "")
  resource_group_name = module.resource_group.name
  location            = module.resource_group.location
  tags                = local.tags
}

module "aks" {
  source = "../../modules/aks"

  name                = "${local.prefix}-aks"
  resource_group_name = module.resource_group.name
  location            = module.resource_group.location
  acr_id              = module.acr.id
  node_count          = var.aks_node_count
  vm_size             = var.aks_vm_size
  kubernetes_version  = var.kubernetes_version
  tags                = local.tags
}

module "frontdoor" {
  count  = var.enable_frontdoor ? 1 : 0
  source = "../../modules/frontdoor"

  name                = "${local.prefix}-afd"
  resource_group_name = module.resource_group.name
  origin_host         = var.frontdoor_origin_host
  origin_path         = "/live"
  tags                = local.tags
}
