# Escaneo CIS con Prowler (sustituto de SCC)

Evaluación del CIS Google Cloud Platform Foundation Benchmark v3.0 sobre el proyecto real, hecha
el 2026-12-03 con Prowler. Sustituye a la evaluación de Security Command Center (SCC) que pide el
criterio "Sin hallazgos críticos ni altos en Security Command Center" del README y el punto 56 de
[`pendientes-apply.md`](pendientes-apply.md) ([`cumplimiento-cis.md`](cumplimiento-cis.md) §6).
Este documento no lleva el ID ni el número del proyecto, correos ni cuentas de facturación: los
comandos usan `<ID>`. Los archivos de salida de Prowler sí los llevan y se guardan fuera del
repositorio, con la evidencia privada del equipo.

## 1. Por qué Prowler y no SCC

- Google: "To activate Security Command Center for a project, the project must be associated
  with an organization" ([activación por proyecto](https://docs.cloud.google.com/security-command-center/docs/activate-scc-for-a-project),
  "Project requirements").
- El proyecto no tiene organización. Verificado el 2026-12-03 con
  `gcloud projects describe <ID> --format=json`: la salida no tiene el campo `parent`.
- El sustituto lo aprobó el equipo: escaneo CIS con Prowler sobre el proyecto desplegado y
  checkov sobre el código en cada PR (`pr.yml`). Prowler no es SCC: sus revisiones no son los
  detectores de Security Health Analytics y la severidad es la de Prowler
  (`prowler/providers/gcp/services/*/*/*.metadata.json`). Se usa el marco CIS **v3.0** porque es
  la versión que evalúa SCC (Compliance Manager, [`cumplimiento-cis.md`](cumplimiento-cis.md)
  §1); cada ID se traduce a la v5.0 del mapa con `cis_3.0_gcp.json` y `cis_5.0_gcp.json` de
  Prowler.

## 2. Cómo se corrió

| Dato | Valor |
|---|---|
| Herramienta | Prowler 5.53.0 (paquete `prowler` de PyPI en un entorno virtual de Python) |
| Marco | `cis_3.0_gcp` (68 revisiones de Prowler) |
| Credenciales | Credenciales de aplicación por defecto (ADC) de una persona del equipo; Prowler solo hace lecturas |
| Escaneo 1 | 2026-12-03, sin mutelist, 2 min 18 s |
| Escaneos 2 a 4 | 2026-12-03, con la mutelist de §5, que creció con cada hallazgo clasificado; el 4 es el resultado final (§5.3) |

```bash
# En Windows, la consola necesita UTF-8 para la tabla de resultados.
export PYTHONIOENCODING=utf-8
prowler gcp --project-ids <ID> --compliance cis_3.0_gcp \
  --output-formats csv json-ocsf --output-directory <carpeta-de-evidencia> \
  --no-banner > escaneo-1.log
# Escaneo 2: el mismo comando con la mutelist.
prowler gcp --project-ids <ID> --compliance cis_3.0_gcp \
  --output-formats csv json-ocsf --output-directory <carpeta-de-evidencia> \
  --mutelist-file <mutelist.yaml> --no-banner > escaneo-2.log
```

Salidas de cada escaneo: el CSV de hallazgos (separado por `;`), el JSON OCSF, el CSV de
cumplimiento `compliance/<nombre>_cis_3.0_gcp.csv` y la bitácora.

## 3. Resultado del escaneo 1

Conteos de la bitácora y del CSV (script de Python fuera del repositorio que cuenta las columnas
`STATUS`, `MUTED` y `SEVERITY`):

| Medida | Valor |
|---|---|
| Hallazgos | 210: 193 PASS y 17 FAIL, 0 silenciados |
| FAIL por severidad | 0 críticos, 11 altos, 6 medios, 0 bajos |
| Revisiones con resultado | 38 de 68; las demás no dieron ningún hallazgo (la bitácora solo muestra los servicios con recursos) |
| Organización | Columna `ACCOUNT_ORGANIZATION_UID` vacía en todas las filas |
| CSV de cumplimiento | 227 filas: 196 PASS, 18 FAIL y 13 MANUAL. El hallazgo del bucket de logs cuenta dos veces: Prowler asigna su revisión a los requisitos 2.2 y 2.3 de la v3.0 |

## 4. Clasificación de los 17 FAIL

"Aceptado" quiere decir que la fila del [ADR 0027](adr/0027-desviaciones-aceptadas-del-cis.md)
ya registra la desviación con su riesgo. "Falso negativo" quiere decir que el control existe en
GCP y Prowler no lo reconoce. "No aplica" quiere decir que GCP no admite el control en ese
recurso. Toda la evidencia es de solo lectura, del 2026-12-03.

| # | Revisión de Prowler (severidad) | Recurso | CIS 3.0 → 5.0 | Clasificación | Evidencia |
|---|---|---|---|---|---|
| 1–9 | `iam_sa_no_administrative_privileges` (alta) | Las nueve cuentas del pipeline `bnt-tf-*` | 1.5 → 1.6 | Aceptado: ADR 0027 fila 1.6 | `gcloud projects get-iam-policy <ID> --format=json`, roles con "admin" de cada `bnt-tf-*`: los mismos que lista la fila 1.6 y ninguno más (`tf-base`: `artifactregistry`, `cloudkms` con condición, `essentialcontacts`, `pubsub`, `projectIamAdmin` dos veces con condición, `storage` con condición y el rol personalizado `<prefix>TfSecretContainerAdmin`; `tf-net`: `compute.instanceAdmin.v1`, `compute.networkAdmin`, `compute.securityAdmin`, `dns`; `tf-net-<env>`: los tres de red y `servicenetworking.networksAdmin`; `tf-wl-<env>`: los once o diez de la fila; `tf-read`: `networkmanagement.admin`) |
| 10 | `cloudstorage_bucket_log_retention_policy_lock` (alta) | Bucket del sink de auditoría `bnt-common-ops-audit-logs-<sufijo>` | 2.3 (y 2.2) → 2.4 (y 2.3) | Aceptado: ADR 0027 fila 2.4 (y 2.3) | `gcloud storage buckets describe gs://<bucket> --format="value(retention_policy)"`: `retentionPeriod=31536000` sin `isLocked`. El bloqueo es irreversible y el proyecto se borra el 4 dic |
| 11 | `iam_account_access_approval_enabled` (alta) | El proyecto | 2.15 → 2.16 | Aceptado: ADR 0027 fila 2.16 (nueva; en el mapa, "Solo con organización") | `gcloud services list --enabled --project=<ID>` no incluye `accessapproval.googleapis.com`; sin `parent` (§1). Google pide Access Transparency en la organización antes de Access Approval (§4.3) |
| 12–14 | `compute_subnet_flow_logs_enabled` (media) | `bnt-dev-net-proxy-usc1`, `bnt-qa-net-proxy-usc1`, `bnt-prod-net-proxy-usc1` | 3.8 → 3.10 | No aplica: subredes proxy-only | `gcloud compute networks subnets describe bnt-<env>-net-proxy-usc1 --region=us-central1 --project=<ID> --format="value(purpose)"`: `REGIONAL_MANAGED_PROXY` en las tres. Las otras nueve subredes del proyecto pasan (§4.2) |
| 15 | `logging_log_metric_filter_and_alert_for_project_ownership_changes_enabled` (media) | El proyecto | 2.4 → 2.5 | Falso negativo | Métrica `bnt-common-ops-audit-owner` y alerta del mismo nombre, habilitada; filtro equivalente (§4.1) |
| 16 | `logging_log_metric_filter_and_alert_for_bucket_permission_changes_enabled` (media) | El proyecto | 2.10 → 2.11 | Falso negativo | Métrica `bnt-common-ops-audit-bucket-iam` y su alerta, habilitada; filtro equivalente (§4.1) |
| 17 | `logging_log_metric_filter_and_alert_for_vpc_firewall_rule_changes_enabled` (media) | El proyecto | 2.7 → 2.8 | Falso negativo | Métrica `bnt-common-ops-audit-firewall` y su alerta, habilitada; filtro equivalente (§4.1) |

Ningún FAIL es crítico. Los 11 altos son desviaciones aceptadas del ADR 0027 (filas 1.6, 2.4 y
2.16); ningún alto queda sin clasificar.

### 4.1 Métricas de auditoría: por qué Prowler no las reconoce

Prowler busca el filtro de CIS como **subcadena literal** del filtro de cada métrica
(`if metric_filter in metric.filter`, en
`prowler/providers/gcp/services/logging/<revisión>/<revisión>.py`) y después una política de
alerta cuyo filtro nombre la métrica. Los filtros de `modules/audit-alerts/main.tf` se escribieron
palabra por palabra como los de la página de hallazgos de SHA, no como los de CIS, así que el
texto no coincide aunque el significado sea el mismo. Las otras cinco métricas (2.6, 2.7, 2.9,
2.10 y 2.12 de la v5.0) sí coinciden y pasan.

Evidencia: `gcloud logging metrics list --project=<ID> --format="table(name,filter)"` lista las
nueve métricas de `audit-alerts`, y `gcloud alpha monitoring policies list --project=<ID>
--format="table(displayName,enabled,conditions[0].conditionThreshold.filter)"` (componente
`alpha` de gcloud; gcloud 531 no tiene `monitoring policies` fuera de él) lista, entre
otras, `bnt-common-ops-audit-owner`, `-bucket-iam` y `-firewall` con `ENABLED True` y el filtro
`metric.type="logging.googleapis.com/user/<métrica>"`.

| Métrica | Filtro que busca Prowler | Filtro de la métrica en GCP | Diferencia |
|---|---|---|---|
| `owner` (2.5) | `(protoPayload.serviceName="cloudresourcemanager.googleapis.com") AND (ProjectOwnership OR projectOwnerInvitee) OR (<REMOVE de roles/owner>) OR (<ADD de roles/owner>)` | `(protoPayload.serviceName="cloudresourcemanager.googleapis.com") AND ( (ProjectOwnership OR projectOwnerInvitee) OR (<REMOVE de roles/owner>) OR (<ADD de roles/owner>) )` | Paréntesis alrededor de los tres `OR` |
| `bucket_iam` (2.11) | `resource.type="gcs_bucket" AND protoPayload.methodName="storage.setIamPermissions"` | `resource.type=gcs_bucket AND protoPayload.methodName="storage.setIamPermissions"` | `gcs_bucket` sin comillas |
| `firewall` (2.8) | `resource.type="gce_firewall_rule" AND (…"compute.firewalls.patch" OR …"compute.firewalls.insert" OR …"compute.firewalls.delete")` | `resource.type="gce_firewall_rule" AND (…"compute.firewalls.insert" OR …"compute.firewalls.patch" OR …"compute.firewalls.delete")` | Orden de los `OR` |

`<REMOVE de roles/owner>` es
`protoPayload.serviceData.policyDelta.bindingDeltas.action="REMOVE" AND protoPayload.serviceData.policyDelta.bindingDeltas.role="roles/owner"`,
igual en los dos; `<ADD …>` igual con `"ADD"`. En la fila de `firewall`, `…` es
`protoPayload.methodName:`, igual en los dos.

Por qué son equivalentes, según el [lenguaje de consultas de Cloud Logging](https://docs.cloud.google.com/logging/docs/view/logging-query-language):

- **owner**: en "Boolean operators", "The `NOT` operator has the highest precedence, followed by
  `OR` and `AND` in that order". `OR` se agrupa antes que `AND`, así que el filtro de Prowler se
  lee `S AND ((P OR I) OR R OR A)`, que es exactamente el de la métrica con sus paréntesis.
- **bucket_iam**: en "Values and conversions", donde se espera una cadena se puede usar texto sin
  comillas si no tiene caracteres especiales (espacios u operadores); `gcs_bucket` no los tiene.
  La misma página usa esa forma en un ejemplo (`resource.type=k8s_cluster`, "must be exactly
  `"k8s_cluster"` except for letter case"). La página no dice con esas palabras que las dos
  formas sean iguales; se deduce de la conversión a cadena.
- **firewall**: solo cambia el orden de los términos de un `OR`.

Comprobación con datos (2026-12-03, solo lectura): `gcloud logging read "<filtro>"
--project=<ID> --freshness=30d --limit=1000 --format="value(insertId)"` con el filtro de Prowler
y con el de la métrica devuelve las mismas entradas en los tres pares (mismo conjunto de
`insertId`): 3 en `owner`, 17 en `bucket_iam` y 8 en `firewall`. Es un respaldo, no la prueba:
en `owner`, la lectura con `AND` antes que `OR` (paréntesis explícitos) también devuelve 3,
así que esas entradas no distinguen las dos lecturas; la equivalencia descansa en la regla de
precedencia citada.

Lo que Prowler no prueba en ninguna de las nueve: que una serie llegue con el tipo de recurso de
la condición, que la alerta se dispare y que llegue el correo (punto 58 de
[`pendientes-apply.md`](pendientes-apply.md)).

### 4.2 Flow logs en las subredes proxy-only

Google: "Proxy-only subnets don't support VPC Flow Logs"
([subredes proxy-only](https://docs.cloud.google.com/load-balancing/docs/proxy-only-subnets),
"Limitations"). Por eso `modules/network-spoke/main.tf` crea las subredes `proxy` sin
`log_config` (omisión de CKV_GCP_26). La revisión de Prowler recorre todas las subredes y solo
mira `enableFlowLogs`, sin el propósito. Las otras nueve subredes (`app` y `run` de cada spoke,
hub, `hub-dr` y `onprem-sim`) pasan. Prowler no revisa el muestreo, así que tampoco marca el 0.5
de dev y qa (desviación 3.10 del ADR 0027).

### 4.3 Access Approval

- Google: "Before enabling Access Approval, you must enable Access Transparency for your
  organization" ([resumen de Access Approval](https://docs.cloud.google.com/assured-workloads/access-approval/docs/overview),
  "Requirements for using Access Approval"); la guía de Terraform pide "Enable Access
  Transparency on your organization" ([Access Approval con Terraform](https://docs.cloud.google.com/assured-workloads/access-approval/docs/using-terraform)).
- Precio: "Access Approval is included with" los planes de Customer Care Standard, Enhanced y
  Premium, sin cargo adicional ([precios](https://cloud.google.com/assured-workloads/access-approval/pricing)).
- El recurso de Terraform existe (`google_project_access_approval_settings`, documentación del
  proveedor `hashicorp/google`), pero sin organización no se cumple el requisito de Access
  Transparency. Que la API lo rechace en un proyecto sin organización es HYPOTHESIS: la
  documentación no lo dice con esas palabras y no se probó (habilitar la API es un cambio en
  GCP). Tampoco se comprobó el plan de soporte del proyecto (prueba gratuita).

## 5. Mutelist y escaneos 2 a 4

La mutelist silencia solo los hallazgos clasificados (los 17 de §4 y los de §5.1 y §5.2), cada
uno con su motivo en `Description`.
Lleva el ID del proyecto, así que vive fuera del repositorio con la evidencia. Formato oficial de
Prowler para GCP (`prowler/config/gcp_mutelist_example.yaml`); `Resources` y `Regions` se
comparan con `re.search`, por eso los patrones van anclados:

```yaml
Mutelist:
  Accounts:
    "<ID>":
      Checks:
        "iam_sa_no_administrative_privileges":
          Regions: ['^global$']
          Resources:
            - '^projects/<ID>/serviceAccounts/bnt-tf-(base|net|net-dev|net-qa|net-prod|wl-dev|wl-qa|wl-prod|read)@<ID>\.iam\.gserviceaccount\.com$'
          Description: "ADR 0027 fila 1.6"
        "cloudstorage_bucket_log_retention_policy_lock":
          Regions: ['^us-central1$']
          Resources: ['^bnt-common-ops-audit-logs-<sufijo>$']
          Description: "ADR 0027 fila 2.4"
        "iam_account_access_approval_enabled":
          Regions: ['^global$']
          Resources: ['^<ID>$']
          Description: "ADR 0027 fila 2.16"
        "compute_subnet_flow_logs_enabled":
          Regions: ['^us-central1$']
          Resources: ['^bnt-(dev|qa|prod)-net-proxy-usc1$']
          Description: "No aplica: proxy-only (§4.2)"
        # compute_instance_encryption_with_csek_enabled (ADR 0027 fila 4.7) y
        # compute_instance_confidential_computing_enabled (fila 4.11), cada una con
        # Regions ['^us-central1$'] y Resources ['^bnt-common-net-dns-usc1$',
        # '^bnt-prod-app-mig-usc1-[a-z0-9]{4}$'] (§5.1 y §5.2). Con DR y GKE, §5.4.
        # Las tres revisiones de métricas (§4.1), cada una con Regions ['^global$'] y
        # Resources ['^<ID>$']:
        # logging_log_metric_filter_and_alert_for_project_ownership_changes_enabled,
        # logging_log_metric_filter_and_alert_for_bucket_permission_changes_enabled y
        # logging_log_metric_filter_and_alert_for_vpc_firewall_rule_changes_enabled.
```

Dos cuidados que salen del código de Prowler 5.53.0:

- Prowler abre la mutelist con `open()` sin codificación, así que usa la del sistema (en el
  Windows del equipo, cp1252). Si la lectura falla, registra el error y corre **sin silenciar
  nada**. La mutelist del equipo es solo ASCII.
- Antes del escaneo 2 se probó la mutelist sin GCP, con `GCPMutelist.is_muted` sobre las filas
  del CSV del escaneo 1: silencia los 17 FAIL y ningún PASS.

### 5.1 Escaneo 2

Corrió el 2026-12-03 (2 min 18.8 s) con la mutelist de los 17, mientras `apply.yml` seguía
aplicando: el proyecto ya tenía la VM DNS de `onprem-sim`, una tercera instancia de Cloud SQL,
un quinto bucket y una cuenta de servicio más que en el escaneo 1.

| Medida | Valor |
|---|---|
| Hallazgos | 234: 215 PASS y 19 FAIL, de los que 17 silenciados |
| FAIL sin silenciar | 2: 0 críticos, 1 alto, 1 medio |
| Revisiones con resultado | 47 de 68 (nueve revisiones de VM nuevas) |

Los dos FAIL nuevos son de la VM DNS de `onprem-sim`; las otras siete revisiones de VM pasan en
ella (sin IP pública, Shielded VM, sin puerto serie, sin reenvío de IP, llaves SSH del proyecto
bloqueadas y sin la cuenta de Compute por defecto):

| # | Revisión de Prowler (severidad) | Recurso | CIS 3.0 → 5.0 | Clasificación | Evidencia |
|---|---|---|---|---|---|
| 18 | `compute_instance_encryption_with_csek_enabled` (alta) | VM `bnt-common-net-dns-usc1` | 4.7 → 4.7 | Aceptado: ADR 0027 fila 4.7 (enmendada el 2026-12-03 para nombrar la VM DNS) | `gcloud compute instances describe bnt-common-net-dns-usc1 --zone=us-central1-b --project=<ID> --format=json`: el disco no tiene `diskEncryptionKey` (cifrado predeterminado de Google). Omisión de CKV_GCP_38 en `stages/2-networks/onprem_dns.tf` |
| 19 | `compute_instance_confidential_computing_enabled` (media) | VM `bnt-common-net-dns-usc1` | 4.11 → 4.11 | Aceptado: ADR 0027 fila 4.11 (enmendada igual) | El mismo `describe`: `e2-micro`, sin `confidentialInstanceConfig` y `onHostMaintenance: MIGRATE` |

Con esas dos clasificaciones la mutelist pasó a nueve revisiones. Probada otra vez sin GCP sobre
el CSV del escaneo 2: silencia los 19 FAIL y ningún PASS.

### 5.2 Escaneo 3

Corrió el 2026-12-03 (1 min 58 s) después de que `apply.yml` terminara con éxito y creara las dos
VM del MIG de prod. Resultado: 253 hallazgos, 230 PASS y 23 FAIL, de los que 19 silenciados; los
4 sin silenciar (2 altos y 2 medios, 0 críticos) son de esas dos VM. Las otras siete revisiones de
VM pasan en ellas.

| # | Revisión de Prowler (severidad) | Recurso | CIS 3.0 → 5.0 | Clasificación | Evidencia |
|---|---|---|---|---|---|
| 20–21 | `compute_instance_encryption_with_csek_enabled` (alta) | Las dos VM de `bnt-prod-app-mig-usc1` | 4.7 → 4.7 | Aceptado: ADR 0027 fila 4.7 (CMEK, no CSEK: es exactamente la desviación) | `gcloud compute instances describe <vm> --zone=<zona> --project=<ID> --format=json`: el disco tiene `diskEncryptionKey.kmsKeyName` con la llave `bnt-prod-sec-compute` del llavero `bnt-prod-sec-keyring-usc1` |
| 22–23 | `compute_instance_confidential_computing_enabled` (media) | Las mismas dos VM | 4.11 → 4.11 | Aceptado: ADR 0027 fila 4.11 | El mismo `describe`: `e2-standard-2`, sin `confidentialInstanceConfig` |

Las VM del MIG se recrean con otro sufijo, así que la mutelist las nombra con
`^bnt-prod-app-mig-usc1-[a-z0-9]{4}$` en esas dos revisiones. Probada sin GCP sobre el CSV del
escaneo 3: silencia los 23 FAIL y ningún PASS.

### 5.3 Escaneo 4 (resultado final)

Corrió el 2026-12-03 (2 min 4 s) sobre el mismo despliegue, con la mutelist final (nueve
revisiones). Prowler salió con código 0; sale con 3 cuando hay algún FAIL y no todos están
silenciados (`prowler/__main__.py`), como en los escaneos 2 y 3.

| Medida | Valor |
|---|---|
| Hallazgos | 253: 230 PASS y 23 FAIL, los 23 silenciados |
| FAIL silenciados por severidad | 0 críticos, 14 altos, 9 medios |
| **FAIL sin silenciar** | **0** (0 críticos, 0 altos) |
| CSV de cumplimiento CIS 3.0 | 271 filas: 234 PASS, 24 FAIL silenciados (el del bucket cuenta dos veces) y 13 MANUAL |

Con el sustituto aprobado, el criterio "sin hallazgos críticos ni altos" queda así: ningún
hallazgo crítico; los 14 altos son desviaciones aceptadas del ADR 0027 (filas 1.6, 2.4, 2.16 y
4.7), que el cliente tiene que aceptar (ADR 0027, "Tipo"). Las 13 filas MANUAL son
recomendaciones sin revisión automática en Prowler; el mapa
([`cumplimiento-cis.md`](cumplimiento-cis.md) §3, columna "3.0") dice cómo se aborda cada una.

### 5.4 Proyecto nuevo, con DR y GKE (escaneos 5 a 7)

El 2026-12-03, en el proyecto creado desde cero para la corrida de 90 minutos, después del
simulacro de DR (`dr_active = true` en prod) y de encender GKE en prod (`apply.yml` 47083422965:
clúster primario en `us-central1` y de DR en `us-east4`). La mutelist es la misma de §5 con el ID
y el nombre visible del proyecto nuevo: Prowler compara las revisiones de proyecto con el nombre
visible, no con el ID.

- **Escaneo 5**, con la mutelist de §5: 365 hallazgos, 317 PASS y 48 FAIL, de los que 23
  silenciados. Sin silenciar: 0 críticos, 8 altos y 17 medios, todos de recursos nuevos.
- **Clasificación de los 25.** 17 entran en desviaciones ya aceptadas. Los 16 de cifrado y de
  Confidential Computing son de las dos VM del MIG de DR (`bnt-prod-app-mig-use4`) y de los seis
  nodos de GKE (tres por clúster): `gcloud compute instances describe` de una VM del MIG de DR y
  de un nodo de cada clúster da en el disco `diskEncryptionKey.kmsKeyName` con la llave
  `bnt-prod-sec-compute` o `bnt-prod-sec-gke` del llavero de su región, y tipo `e2-standard-2`.
  Es la misma desviación de las filas 4.7 (8 altos) y 4.11 (8 medios), que ya nombran el MIG y
  GKE. La subred `bnt-prod-net-proxy-use4` es proxy-only (`REGIONAL_MANAGED_PROXY`, §4.2). Los
  otros 8 quedan abiertos (tabla de abajo).
- **Mutelist ampliada**: `^us-east4$` en esas tres revisiones; en las de VM,
  `^bnt-prod-app-mig-(usc1|use4)-[a-z0-9]{4}$` y
  `^gke-bnt-prod-app-gke-bnt-prod-app-np--[0-9a-f]{8}-[a-z0-9]{4}$` (GKE recorta el nombre del
  clúster, así que los nodos de los dos clústeres tienen el mismo prefijo); en la de flow logs,
  `^bnt-prod-net-proxy-use4$`.
- **Escaneo 6** con esa mutelist y **escaneo 7**, el mismo comando en cámara: 365 hallazgos,
  317 PASS, 48 FAIL, 40 silenciados (22 altos y 18 medios), ningún PASS silenciado. **Sin
  silenciar: 0 críticos, 0 altos y 8 medios.** Prowler sale con código 3 por esos 8.

Los 8 medios quedan abiertos, sin clasificar en el ADR 0027:

| Revisión (severidad) | Recurso | Qué falta |
|---|---|---|
| `compute_instance_block_project_wide_ssh_keys_disabled` (media) | Los seis nodos de GKE | Los metadatos de los nodos (`local.node_metadata` en `modules/gke/main.tf`) no llevan `block-project-ssh-keys`. Propuesta: agregarlo; cambia los metadatos del pool, así que GKE recrearía los nodos (HYPOTHESIS) |
| `compute_subnet_flow_logs_enabled` (media) | Las subredes `gke-…-pe-subnet` de los dos clústeres | Las crea GKE para el endpoint privado del plano de control (salieron como no administradas en `drift.yml` 47087125439; desde el PR #22 las permite una regla). Propuesta: declarar la subred en el módulo con flow logs |

## 6. Cómo repetirlo

1. Entorno: `python -m venv venv` y `venv/bin/pip install prowler==5.53.0` (en Windows,
   `venv\Scripts\pip`). Credenciales: `gcloud auth application-default login` con una cuenta
   que pueda leer el proyecto; Prowler no escribe nada.
2. Escaneo sin mutelist (§2) para ver todo lo que marca Prowler.
3. Clasificar cada FAIL contra el [ADR 0027](adr/0027-desviaciones-aceptadas-del-cis.md) y
   §4. Un FAIL que no esté en esas listas es un hallazgo nuevo: se corrige en el código o se
   registra en el ADR, no se silencia directo.
4. Agregar a la mutelist solo lo clasificado, con su motivo; probarla sin GCP sobre el CSV
   anterior (§5) y volver a correr con `--mutelist-file`. Si aparece un FAIL nuevo, se clasifica
   igual (paso 3) antes de silenciarlo. El criterio se cumple si la tabla "Overview Results" de
   la bitácora y el CSV no dejan ningún FAIL crítico ni alto sin silenciar. Con todos los FAIL
   clasificados y silenciados, Prowler sale con código 0.

## 7. Límites

- Prowler no es SCC: un detector de SHA podría marcar algo que Prowler no revisa, y al revés.
  Este escaneo sustituye la evaluación porque SCC no se puede activar sin organización (§1); no
  la reproduce.
- Silenciar documenta un hallazgo, no lo cumple (ADR 0027, "Alternativas consideradas"). Las
  filas aceptadas siguen siendo desviaciones del CIS.
- Las tres revisiones de métricas se silencian por proyecto, no por métrica: si alguien borrara
  una de esas métricas, el hallazgo seguiría silenciado. La evidencia de §4.1 vale para el
  2026-12-03.
- El escaneo ve el proyecto como estaba en ese momento (escaneo 4: después del `apply.yml` del
  2026-12-03, con la VM DNS y las dos VM del MIG de prod). Lo que se cree después necesita otro
  escaneo; la mutelist no silencia recursos nuevos salvo las VM que recree el MIG de prod.
