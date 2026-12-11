data "azurerm_client_config" "current" {}

resource "random_string" "sfx" {
  length  = 5
  upper   = false
  special = false
}

resource "random_password" "pg" {
  length  = 24
  special = false
}

locals {
  sfx  = random_string.sfx.result
  tags = { Project = "go-federated-graph-search", Ephemeral = "true", ManagedBy = "terraform", Owner = "alvieirvansyah" }
}

resource "azurerm_resource_group" "rg" {
  name     = "rg-go-federated-graph-search"
  location = var.location
  tags     = local.tags
}

# ---------- registry and cluster ----------
resource "azurerm_container_registry" "acr" {
  name                = "acrfedgraph${local.sfx}"
  resource_group_name = azurerm_resource_group.rg.name
  location            = var.location
  sku                 = "Basic"
  admin_enabled       = true
  tags                = local.tags
}

resource "azurerm_kubernetes_cluster" "aks" {
  name                = "aks-go-federated-graph-search"
  resource_group_name = azurerm_resource_group.rg.name
  location            = var.location
  dns_prefix          = "fedgraph${local.sfx}"
  sku_tier            = "Free"
  tags                = local.tags

  default_node_pool {
    name            = "default"
    node_count      = 1
    vm_size         = var.aks_vm_size
    os_disk_size_gb = 30
  }
  identity {
    type = "SystemAssigned"
  }
  network_profile {
    network_plugin    = "kubenet"
    load_balancer_sku = "standard"
  }
}

# The cluster's outbound IP is the only address allowed through the PostgreSQL firewall.
data "azurerm_public_ip" "aks_out" {
  name                = split("/", tolist(azurerm_kubernetes_cluster.aks.network_profile[0].load_balancer_profile[0].effective_outbound_ips)[0])[8]
  resource_group_name = azurerm_kubernetes_cluster.aks.node_resource_group
}

# ---------- PostgreSQL Flexible Server (inventory and pricing) ----------
resource "azurerm_postgresql_flexible_server" "pg" {
  name                          = "psql-fedgraph-${local.sfx}"
  resource_group_name           = azurerm_resource_group.rg.name
  location                      = var.location
  version                       = "16"
  administrator_login           = "fedgraph"
  administrator_password        = random_password.pg.result
  sku_name                      = var.pg_sku_name
  storage_mb                    = 32768
  backup_retention_days         = 7
  geo_redundant_backup_enabled  = false
  public_network_access_enabled = true
  tags                          = local.tags

  lifecycle {
    ignore_changes = [zone]
  }
}

resource "azurerm_postgresql_flexible_server_database" "fedgraph" {
  name      = "fedgraph"
  server_id = azurerm_postgresql_flexible_server.pg.id
  charset   = "UTF8"
  collation = "en_US.utf8"
}

resource "azurerm_postgresql_flexible_server_firewall_rule" "aks" {
  name             = "aks-outbound"
  server_id        = azurerm_postgresql_flexible_server.pg.id
  start_ip_address = data.azurerm_public_ip.aks_out.ip_address
  end_ip_address   = data.azurerm_public_ip.aks_out.ip_address
}

# ---------- Key Vault: holds the database URL that deploy.sh turns into a Kubernetes Secret ----------
resource "azurerm_key_vault" "kv" {
  name                       = "kv-fedgraph-${local.sfx}"
  resource_group_name        = azurerm_resource_group.rg.name
  location                   = var.location
  tenant_id                  = data.azurerm_client_config.current.tenant_id
  sku_name                   = "standard"
  soft_delete_retention_days = 7
  purge_protection_enabled   = false
  tags                       = local.tags

  access_policy {
    tenant_id          = data.azurerm_client_config.current.tenant_id
    object_id          = data.azurerm_client_config.current.object_id
    secret_permissions = ["Get", "List", "Set", "Delete", "Purge", "Recover"]
  }
}

resource "azurerm_key_vault_secret" "database_url" {
  name         = "database-url"
  value        = "postgres://fedgraph:${random_password.pg.result}@${azurerm_postgresql_flexible_server.pg.fqdn}:5432/fedgraph?sslmode=require"
  key_vault_id = azurerm_key_vault.kv.id
  tags         = local.tags
}
