# Cómputo (ADR 0012): GKE para contenedores, MIG para VM y Cloud Run para servicios sin estado,
# cada uno con su interruptor. Un for_each por región activa (local.compute_regions, llaves
# primary y dr): con dr_active se agrega la instancia "dr" en dr_region, con subredes app_dr y
# run_dr y llaves KMS de esa región.

module "gke" {
  source   = "../../../../modules/gke"
  for_each = var.enable_gke ? local.compute_regions : {}

  project_id   = var.project_id
  prefix       = var.prefix
  environment  = var.environment
  location     = each.value
  region_codes = var.region_codes
  # <prefix>-<env>-<app>-gke[-dr] (ADR 0029 §4).
  cluster_name = local.gke_cluster_names[each.key]

  network        = local.network_self_link
  subnet         = local.subnets[local.subnet_keys[each.key].app].self_link
  pods_range     = local.pods_range_name
  services_range = local.services_range_name
  # /28 que reserva el spoke (salida reserved_cidrs de 2-networks/<env>): el mismo valor que usa
  # la regla de firewall del plano de control. La postcondición del estado de red lo exige.
  master_cidr                = try(local.reserved_cidrs[local.subnet_keys[each.key].gke_master], null)
  master_authorized_networks = var.gke_master_authorized_networks

  release_channel              = var.gke_release_channel
  gke_node_pools               = var.gke_node_pools
  node_service_account         = local.service_accounts["gke_nodes"]
  kms_key                      = local.kms_key_ids[each.value]["gke"]
  authenticator_security_group = var.gke_authenticator_security_group
  # lb_backend en los nodos: el firewall del spoke solo deja pasar al balanceador hacia esa etiqueta.
  node_resource_manager_tags = local.gke_node_secure_tags
  enable_backup_agent        = true
  deletion_protection        = var.deletion_protection
  # Solo la instancia de DR se puede retirar (vuelta a la primaria, runbook 04).
  teardown = each.key == "dr" && var.dr_teardown
  # Apagado fuera de horario (off_hours.tf): Terraform ignora el autoscaling de los pools, que
  # cambian los trabajos de Cloud Scheduler. Encenderlo o apagarlo reemplaza los pools.
  scheduled_scaling = local.off_hours_enabled

  labels = local.labels

  depends_on = [terraform_data.upstream_checks]
}

# Workload Identity: el enlace de la cuenta de Kubernetes <application>-<environment>/<cuenta> a
# la cuenta workload lo crea 1-base (gke_workload_identity_bindings) después del primer clúster
# del proyecto; esta raíz no administra IAM de cuentas de servicio (service_accounts.tf).

locals {
  # Metadatos de las VM del MIG. La imagen (copia de Debian 12) no sirve HTTP: sin el guion de
  # arranque la verificación de salud falla y la autocuración recrea la VM sin fin. El guion
  # (files/mig-startup.sh) levanta un servicio systemd que responde 200 en la ruta y el puerto
  # de la verificación de salud, sin instalar paquetes, e instala dnsutils si hay salida por el
  # Cloud NAT del spoke. Corre en cada arranque y es idempotente.
  # VERIFICAR-EN-APPLY: que la VM del MIG quede HEALTHY (gcloud compute instance-groups managed list-instances) y que dig exista tras el arranque.
  mig_metadata = {
    startup-script = templatefile("${path.module}/files/mig-startup.sh", {
      http_port         = var.mig_http_port
      health_check_path = var.mig_health_check_path
    })
  }
}

module "mig" {
  source   = "../../../../modules/compute-mig"
  for_each = var.enable_mig ? local.compute_regions : {}

  project_id   = var.project_id
  prefix       = var.prefix
  environment  = var.environment
  region       = each.value
  region_codes = var.region_codes

  subnet          = local.subnets[local.subnet_keys[each.key].app].self_link
  image           = var.mig_image
  machine_type    = var.mig_machine_type
  min_replicas    = var.mig_min_replicas
  max_replicas    = var.mig_max_replicas
  service_account = local.service_accounts["mig"]

  # Apagado fuera de horario (off_hours.tf): mig_min_replicas VM durante el horario encendido y
  # 0 fuera de él, con el programa de escalado nativo del autoescalador (sin señal de CPU).
  business_hours = local.mig_business_hours
  kms_key        = local.kms_key_ids[each.value]["compute"]

  named_ports = { http = var.mig_http_port }
  health_check = {
    protocol     = "HTTP"
    port         = var.mig_http_port
    request_path = var.mig_health_check_path
  }
  # Guion de arranque con el servidor de la verificación de salud (local.mig_metadata).
  metadata = local.mig_metadata
  # Etiquetas seguras lb_backend e iap_ssh del spoke (reglas de firewall de su VPC).
  resource_manager_tags = local.mig_secure_tags

  labels = local.labels

  depends_on = [terraform_data.upstream_checks]
}

module "cloud_run" {
  source   = "../../../../modules/cloud-run"
  for_each = var.enable_cloud_run ? local.compute_regions : {}

  project_id   = var.project_id
  prefix       = var.prefix
  environment  = var.environment
  region       = each.value
  region_codes = var.region_codes

  image           = var.cloud_run_image
  container_port  = var.cloud_run_container_port
  max_instances   = var.cloud_run_max_instances
  network         = local.network_self_link
  subnet          = local.subnets[local.subnet_keys[each.key].run].self_link
  service_account = local.service_accounts["run"]
  kms_key         = local.kms_key_ids[each.value]["run"]

  # Siempre es backend del balanceador externo (load_balancing.tf): ADR 0020, entrada interna y
  # del balanceador, sin verificación de invocador y sin allUsers.
  public_via_load_balancer = true
  deletion_protection      = var.deletion_protection
  # Solo la instancia de DR se puede retirar (vuelta a la primaria, runbook 04).
  teardown = each.key == "dr" && var.dr_teardown

  labels = local.labels

  depends_on = [terraform_data.upstream_checks]
}
