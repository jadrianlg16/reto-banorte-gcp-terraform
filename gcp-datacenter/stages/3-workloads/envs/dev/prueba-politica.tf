# PRUEBA DE POLÍTICA: NO INTEGRAR. PR de demostración (escena 2 del video,
# docs/plan-presentacion-final.md §2): un bucket público, sin acceso uniforme y sin etiquetas
# obligatorias. pr.yml tiene que dejarlo en rojo (checkov y Conftest: bucket_public_access,
# bucket_uniform_access, iam_public_principal y required_labels) y el PR se cierra sin integrar.
resource "google_storage_bucket" "prueba_publica" {
  project                     = var.project_id
  name                        = "${var.prefix}-dev-data-prueba-publica"
  location                    = var.primary_region
  uniform_bucket_level_access = false
  public_access_prevention    = "inherited"
}

resource "google_storage_bucket_iam_member" "prueba_publica" {
  bucket = google_storage_bucket.prueba_publica.name
  role   = "roles/storage.objectViewer"
  member = "allUsers"
}
