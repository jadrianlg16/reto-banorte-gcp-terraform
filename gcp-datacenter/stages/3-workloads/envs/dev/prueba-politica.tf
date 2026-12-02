# Prueba de política, NO INTEGRAR. PR de demostración (escena 2 del video,
# docs/plan-presentacion-final.md §2). El cambio pasa las revisiones estáticas (fmt, validate,
# tflint, checkov) y el plan se publica en el PR, pero viola dos reglas de Conftest sobre el plan:
# - resource_locations: una dirección en europe-west1, fuera de us-central1 y us-east4;
# - required_labels: managed_by = "manual" en lugar de "terraform".
# pr.yml tiene que dejar en rojo la comprobación de Conftest y plan-gate. El PR se cierra sin
# integrar.
resource "google_compute_address" "prueba_politica" {
  project      = var.project_id
  name         = "${var.prefix}-dev-net-prueba-euw1"
  region       = "europe-west1"
  address_type = "INTERNAL"
  labels       = { managed_by = "manual" }
}
