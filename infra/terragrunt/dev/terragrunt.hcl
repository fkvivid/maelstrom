include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  # Copy all of infra/ so ../../modules paths in environments/dev resolve correctly.
  source = "${dirname(dirname(find_in_parent_folders("root.hcl")))}//environments/dev"
}

inputs = {
  project     = "maelstrom"
  environment = "dev"
  location    = "eastus"
}
