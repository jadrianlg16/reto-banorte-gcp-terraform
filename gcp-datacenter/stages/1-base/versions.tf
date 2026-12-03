terraform {
  required_version = ">= 1.9"
  required_providers {
    google = { source = "hashicorp/google", version = "~> 6.0" }
    # time_sleep entre las tandas de cuentas de ejecución (runtime_accounts.tf, punto 28 de
    # pendientes-apply.md). No crea nada en GCP.
    time = { source = "hashicorp/time", version = "~> 0.13" }
  }
}
