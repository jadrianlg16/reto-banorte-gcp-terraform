# Plan para terminar el proyecto: despliegue, verificación, video, evidencia y cierre

Equipo 2, TC3003B, socio formador Banorte. Plan del 2026-12-01, hecho solo con lecturas locales (no se abrió `docs/` de la raíz ni `labs/README.md`). Rutas relativas a `gcp-datacenter/` salvo que empiecen con `.github/` o `CLAUDE.md`. Quien ejecuta todo es el dueño del repositorio (en adelante "el usuario"), desde su equipo Windows con Git Bash. El usuario es `owner` del proyecto y `billing.admin` de la cuenta de facturación, así que no depende del compañero para ningún paso.

Lo que no está comprobado va marcado **HYPOTHESIS**. Costos: precios de lista leídos el 2026-11-23 y recalculados el 2026-11-24 en `docs/estimacion-de-costos.md`; son estimación, no factura.

**Versión revisada (2026-12-01).** Un segundo agente revisó el borrador contra los requisitos y la prueba gratuita; sus hallazgos se aplicaron aquí y los tres de más peso se comprobaron otra vez con `gcloud`:

- **Cloud Armor:** `SECURITY_POLICY_CEVAL_RULES` = 20, y cada política lleva 10 reglas con expresión (9 OWASP de `modules/cloud-armor/variables.tf:57-65` más `cve-canary`, `main.tf:44-52`). Caben dos entornos con balanceador, no tres.
- **Facturación:** la cuenta está en **MXN** y el usuario tiene `roles/billing.admin` en ella. El compañero ya no hace falta para nada.
- **Sufijos:** `name_suffix` (`stages/1-base/variables.tf:34`) y `bucket_name_suffix` (`stages/3-workloads/envs/*/variables.tf:573`) existen.

**Estado al 2026-12-02** (detalle y evidencia en [`despliegue-prueba-gratuita.md`](despliegue-prueba-gratuita.md) §3 y §6; horas locales):

| Fase | Estado | Evidencia |
|---|---|---|
| 0 y 1 | Hecho | Decisiones de la sección 4 tomadas el 2026-12-01; crédito leído (5,605.01 MXN, `despliegue-prueba-gratuita.md` §1.1); `main` al día con los PR #5 a #7 |
| 2 | Hecho | `0-bootstrap` aplicado a mano de 00:05 a 00:11 y grabado; segundo plan con el backend `gcs` sin cambios |
| 3 | Hecho | Variables de GitHub; la primera subida de `GCP_TFVARS_JSON` desde PowerShell 5.1 llevó BOM y se volvió a subir desde Git Bash ([transferencia](transferencia-de-conocimiento.md)) |
| 4 | Hecho en el cuarto intento | 46824239644 (`init`, PR #8), 46929070967 (`1-base`, PR #10), 46933340320 (prueba de humo, PR #11) y 46941537473, la primera cadena completa en verde. Arreglo del tablero de dev: PR #12 |
| 5 | Hecho | 46958993442 falla (Artifact Registry Reader, PR #13); 46965091280 en verde con Cloud Run, balanceador y Cloud Armor en dev y prod; 46971274044 en verde con nombres de sslip.io y certificados `ACTIVE` (PR #14 antes) |
| 6.1 | Hecho | `drift.yml` 46974125950: ocho raíces sin cambios y 0 recursos no administrados, después del PR #15 |
| 6.2 | Hecho | Recorrido por la consola grabado el 2026-12-02 (escena 4, unos 7 min en bruto): redes, peerings, VPN y BGP, Cloud Run, balanceadores, Cloud Armor, la aplicación por HTTPS en dev y prod, Cloud SQL, KMS, Secret Manager (solo nombres), Artifact Registry, Storage, Monitoring y Logging. Sin IAM ni Facturación |
| 6.3 | Hecho | PR #16 (`fix/prueba-politica`): Conftest con 3 fallas y `plan-gate` en rojo en `pr.yml` 46973830840; grabado y cerrado sin integrar ([despliegue](despliegue-prueba-gratuita.md) §4.1) |
| 6.4 | No se hizo | Sin VM DNS ni MIG de prod (D10) |
| 6.5 | Sin registro | La activación de SCC no consta en la evidencia |
| 6.6 | En parte | `destroy.yml` 46981969680: dev destruido (28 recursos), grabado; búsqueda de huérfanos en rojo por un respaldo retenido de Cloud SQL, borrado a mano con el sí del dueño, cuya entrada sigue en Cloud Asset (segundo intento también en rojo). `GCP_DISABLED_ENVS=dev` |
| 6.7 | En curso | Esta rama, `verif/2026-12-02` |
| 7 | En parte | Evidencia y grabaciones fuera del repositorio ([plan de la presentación](plan-presentacion-final.md) §2, "Grabaciones del 2026-12-02"); edición del video y entregables, pendientes |
| 8 | Pendiente | Cambio del 2026-12-02 (decisión del dueño, enmienda a D14): como queda crédito, el proyecto sigue encendido (qa, prod, hub y `1-base`) hasta el viernes 4 dic y se borra ese día; después, volver el repositorio a privado y desvincular la facturación |

Riesgos de la sección 5 resueltos el 2026-12-02: R1 (crédito leído), R2 y R4 (las dos políticas de Cloud Armor, los routers, la VPN, los peerings y las tres instancias de Cloud SQL se crearon dentro de la cuota), R3 (etiquetas seguras con padre proyecto creadas en los spokes, punto 110), R5 en lo de Cloud SQL (la instancia REGIONAL de prod se creó; el tope de vCPU no se probó, no hay cómputo), R6 (WIF autenticó cada `apply`, puntos 123 y 156), R7 (huella del plan igual a la revisada y refresco con `tf-read` sin errores, puntos 50 y 117), R8 (la prueba de humo pasó después del PR #11; `UNKNOWN_IP` aceptado, punto 50), R9 (la imagen publicada por el dueño pasó Binary Authorization; el 403 era de lectura del repositorio, PR #13), R10 (sslip.io), R14 (la primera ejecución falló en cámara y se corrigió con PR) y R19 (0 no administrados después del PR #15). Siguen abiertos R12 (destroy del spoke), R13 (repositorio público), R15 (SCC sin organización), R16 (consumo después de cerrar el proyecto) y R18 (el presupuesto no avisa en prueba gratuita).

---

## 0. Resumen de las conclusiones

1. **El diseño completo (escenario A) no se despliega.** No cabe en el crédito (80.50 a 117.35 USD/día, `docs/estimacion-de-costos.md:19`) y, con el código de entonces, GKE no se podía encender sin un dominio con grupo `gke-security-groups@<dominio>` (desde el PR #18 el código ya no lo exige: `stages/3-workloads/envs/prod/variables.tf:287-296`; sin ejecutar en GCP, punto 161 de los pendientes). Se despliega el **escenario B**: tres entornos con Cloud SQL, VPN primaria, y Cloud Run con balanceador y Cloud Armor **solo en dev y prod**. Sin GKE, MIG, Filestore, Memorystore, balanceador interno ni DR. Cuesta unos 19 a 21 USD/día (`docs/estimacion-de-costos.md:20`, menos un balanceador).
2. **Las cuotas alcanzan para el escenario B**, con `NETWORKS` en 5 de 5 y `SECURITY_POLICY_CEVAL_RULES` en 20 de 20, ambos sin margen. No hace falta pedir aumentos, así que **no hace falta pasar a cuenta de pago**; recomiendo no hacerlo.
3. **Tres días encendido cuestan unos 60 a 85 USD** (`docs/estimacion-de-costos.md:23`, ajustado). El crédito restante y la fecha de fin los ve el propio usuario en Facturación → Créditos, porque es `billing.admin`.
4. **Hay tres cosas que rompen o engañan en este proyecto y hay que resolver antes del apply grabado:**
   - la política de denegación, ya resuelta: va en `false`;
   - el presupuesto, que se expresa en la moneda de la cuenta (MXN) y no avisaría durante la prueba gratuita por `INCLUDE_ALL_CREDITS` (`stages/0-bootstrap/main.tf:283`);
   - la bóveda de Backup and DR, que pone un gravamen en el proyecto e impediría borrarlo al final (`docs/pendientes-apply.md`, punto 86).
5. **Fecha:** el backlog maneja entrega el 3 dic y ensayo el 2 dic (`docs/backlog.md:16`, `docs/plan-presentacion-final.md:166-167`). Quedan dos días. El simulacro de DR y la evaluación con SCC no caben; se entregan como "diseñado, sin medir", que es lo que ya pide la lámina 12 (`docs/plan-presentacion-final.md:45`).
6. **Cierre:** destroy de dev (y qa) por el pipeline, evidencia fuera del proyecto, `GCP_ENABLED=false`, borrar el proyecto y volver el repositorio a privado.

---

## 1. Encaje en la prueba gratuita

### 1.1 Cuota por cuota

Límites: los leídos hoy con `gcloud` (registrados en el punto 9 de `docs/pendientes-apply.md`, rama `verif/2026-12-01`). "B" es lo que se va a desplegar; "A" es el diseño completo de los ejemplos.

| Cuota (límite) | Uso en B | Uso en A | Veredicto |
|---|---|---|---|
| `NETWORKS` (5) | 5: hub, `onprem-sim`, dev, qa, prod (ADR 0029 §6) | 5 | Cabe sin margen. Ninguna red extra: nada de Terratest en este proyecto, nada creado a mano |
| `CPUS_ALL_REGIONS` (32), `E2_CPUS` por región (24) | 0 vCPU de Compute. Con los opcionales: 4 (MIG de prod, 2 × e2-standard-2) más la e2-micro de la VM DNS | Mínimo 18 (GKE 3 × e2-standard-4 = 12, MIG prod 4, MIG qa 2); máximo del autoescalado 54 (36 + 12 + 6) | B cabe. A cabe solo en el mínimo; el autoescalado y una conmutación a DR con cómputo (otros 16 en `us-east4`, total 34) no caben |
| `INSTANCES` por región (24) | 0 a 3 | 6 a 18 | Cabe |
| `SSD_TOTAL_GB` por región (500) | 0; con MIG de prod, 100 (2 × 50 GB pd-balanced) | 450 en el mínimo (300 de nodos + 150 de MIG); se excede al escalar. HYPOTHESIS: que pd-balanced cuente en esta cuota | B cabe |
| `STATIC_ADDRESSES` e `IN_USE_ADDRESSES` globales (8) | 3: una IP global por balanceador externo (`modules/load-balancer/main.tf:177`) | 3 | Cabe |
| `IN_USE_ADDRESSES` por región (8) | `us-central1`: hasta 3 de Cloud NAT (`AUTO_ONLY`, `modules/network-spoke/main.tf:216`; puede tomar IP también por Cloud Run, que sale con `ALL_TRAFFIC` por la VPC, `modules/cloud-run/variables.tf:101-104`) y 4 de las interfaces de los dos gateways de HA VPN. HYPOTHESIS: que las IP de HA VPN cuenten en esta cuota | Igual, más 4 y 1 en `us-east4` | Cabe aun en el peor caso (7 de 8), sin margen para más |
| `FORWARDING_RULES` (15) | 6: reglas 443 y 80 por entorno (`modules/load-balancer/main.tf:259`, `:294`) | 6 globales; las del balanceador interno son regionales | Cabe |
| `URL_MAPS` (10) | 6: mapa y redirección por entorno (`main.tf:217`, `:273`) | 6 | Cabe |
| `TARGET_HTTPS_PROXIES` (10) | 3 | 3 | Cabe |
| `SSL_CERTIFICATES` (10) | 3; 4 mientras se reemplaza uno al cambiar el dominio (`create_before_destroy`, `main.tf:189-199`) | 3 | Cabe |
| `SECURITY_POLICIES` (10), `SECURITY_POLICY_RULES` (100), **`SECURITY_POLICY_CEVAL_RULES` (20)** | 2 políticas (dev y prod), 10 reglas con expresión cada una: **20 de 20** | 3 políticas, 30 reglas con expresión | **Con tres entornos con balanceador no cabe** (30 > 20) y la raíz no deja quitar reglas desde el JSON (`stages/3-workloads/envs/prod/load_balancing.tf:166-176`). Por eso Cloud Run y el balanceador van solo en dev y prod. HYPOTHESIS menor: que `evaluatePreconfiguredWaf` cuente como CEVAL; se asume que sí |
| `BACKEND_SERVICES` (50), `HEALTH_CHECKS` (75) | 3 y pocas | Menos de 15 | Cabe |
| `GPUS_ALL_REGIONS` (0) | 0 | 0 | No se usan |
| Routers (10), túneles (10) y gateways de VPN (5), políticas de firewall de red (10) | 6 routers (hub 2, `onprem-sim` 1, un NAT por spoke), 2 gateways HA, 4 túneles, 5 políticas | 8 routers, 4 gateways, 8 túneles | Cabe (leído por el revisor con `gcloud compute project-info describe`). Peerings por red: sin leer, se ven en la consola |
| Instancias de Cloud SQL | 3 (prod REGIONAL) | 4 con la réplica | **Sin leer.** HYPOTHESIS: que no cuenten en las cuotas de Compute y que la prueba gratuita no limite su número ni la alta disponibilidad |
| Filestore 1024 GiB REGIONAL, Memorystore | No se usan | Sí | Sin leer; no se despliegan |

Comprobación barata de lo que falta (solo lectura, sin costo), antes de la fase 2:

```bash
gcloud compute project-info describe --project=<ID> --flatten=quotas \
  --format="table(quotas.metric,quotas.limit,quotas.usage)" \
  | grep -E "ROUTERS|VPN|SECURITY_POLICY|PEERING|FIREWALL|INTERNAL_ADDRESSES|SUBNETWORKS|TARGET_HTTP_PROXIES|NETWORK_ENDPOINT"
```

Lo que tampoco salga ahí (peerings por red, Cloud SQL) se mira en la consola, IAM y administración → Cuotas y límites del sistema. Como la cadena de `apply.yml` es secuencial y se detiene en el primer error, una cuota insuficiente aparece en el hub o en el spoke de dev, antes de crear Cloud SQL (lo caro).

### 1.2 Qué se apaga o se reduce, y por qué

| Pieza | Decisión | Motivo |
|---|---|---|
| GKE (`enable_gke`) | Apagado en los tres entornos | Al decidirlo exigía `gke_authenticator_security_group` con forma `gke-security-groups@<dominio>`, y sin organización no hay dominio ni grupo. Desde el PR #18 (`2da03a1`) el código ya no lo exige: con el grupo en `null` el clúster se crea sin Google Groups for RBAC (`stages/3-workloads/envs/prod/variables.tf:287-296`, `modules/gke/main.tf:78-89`); crearlo así está pendiente de ejecutar (punto 161 de los pendientes). Además cuesta 396 USD/mes en el mínimo y usa 12 de 24 vCPU E2 |
| Filestore, Memorystore, balanceador interno | Apagados | 460.80, 295.65 y 109.50 USD/mes (`docs/estimacion-de-costos.md:564-570`); no los pide el video (`docs/plan-presentacion-final.md:99-109`) |
| DR (`enable_vpn_dr`, `enable_dr`) | Apagado; `dr_environments = []` en `1-base` | 384.82 USD/mes (`estimacion-de-costos.md:428`), y el simulacro no cabe en dos días. Con `dr_environments = []` no se crean 7 llaves de DR que no se pueden borrar (`estimacion-de-costos.md:608-611`) |
| Backup and DR (`enable_backup`) | **Apagado en los tres entornos** | La bóveda tiene retención forzada de 30 días y, según el punto 86 de los pendientes, Backup and DR pone un gravamen en el proyecto con respaldos retenidos: bloquearía el destroy de dev y el borrado del proyecto |
| Apagado fuera de horario (`off_hours_shutdown`) | Apagado en dev y qa | Con Cloud SQL detenida de noche fallan la prueba de humo y los apply (guía, sección D.3) |
| MIG de qa | Apagado | No aporta al video |
| MIG de prod y VM DNS de `onprem-sim` | **Opcional, bloque corto** (fase 6) | Es lo único que cierra el criterio "una VM de prod alcanza on-premises y resuelve su DNS". 3.55 USD/día el MIG (107.84 USD/mes, `estimacion-de-costos.md:389`) y 0.25 USD/día la VM (`:445`) |
| Cloud Run + balanceador + Cloud Armor | **Encendido en dev y prod**, en la segunda ejecución; qa sin balanceador | Lo pide el video (escena 4). La cuota de reglas con expresión (20) solo deja dos políticas. 35.25 USD/mes por entorno (`estimacion-de-costos.md:645`) |
| VPN primaria (4 túneles) | Encendida | No tiene interruptor en modo simulado; 4.80 USD/día (`estimacion-de-costos.md:513`) |
| Etiqueta de protección (`enable_protection_tags`) | Recomiendo `false` | Sin política de denegación la etiqueta no protege nada, y sus 11 enlaces son HYPOTHESIS (puntos 90 a 92): es riesgo de fallo en el único apply grabado, sin ninguna ganancia |
| Política de denegación (`enable_deny_policy`) | `false`, obligatorio | Punto 93: "Falló el 2026-12-01" |

### 1.3 Crédito

Estimación con `docs/estimacion-de-costos.md` (precios del 2026-11-23, recálculo del 2026-11-24; no incluye salida a Internet, impuestos ni tráfico entre zonas, `:99-102`):

| Concepto | USD |
|---|---:|
| Escenario B, 3 días encendido (del 1 al 3 dic) | 61.14 a 65.61 (`:484`) |
| Menos Backup and DR apagado | centavos |
| Opcional: MIG de prod, 1 día | 3.55 más unos centavos de NAT y firewall |
| Opcional: VM DNS de `onprem-sim`, 1 día | 0.25 |
| Margen por reintentos, un cuarto día o Connectivity Tests extra (20 gratis al mes, luego 0.15 cada una) | 20 |
| **Total esperado** | **65 a 90** |

Un balanceador menos (qa) resta unos 1.2 USD/día, así que el total esperado queda en **60 a 85 USD**.

Alcanza con holgura **si queda crédito equivalente a unos 120 USD y la prueba no vence antes del 4 dic**. La cuenta está en MXN: el umbral se compara con lo que muestra Facturación → Créditos. Lo revisa el propio usuario, que es `billing.admin` (D2). Como referencia, 300 USD cubren 13.7 a 14.7 días del escenario B (`:485`).

Atención: mientras se depura, dev cuesta menos, pero la cadena sigue sola a qa y prod en cuanto dev pasa; desde ese momento el reloj corre a unos 21 USD/día.

### 1.4 Pasar a cuenta de pago: opcional, y recomiendo no hacerlo

- **No hace falta:** B no necesita aumentos de cuota, GPU, Windows, Marketplace ni VMware Engine, que son las limitaciones leídas hoy en la documentación de Google.
- **Qué cambiaría:** se podrían pedir aumentos (sin garantía de plazo, y no hay tiempo), y al vencer los 90 días o agotarse el crédito el uso se cobraría a la tarjeta de la cuenta (la del compañero) en lugar de detenerse.
- **Por qué conviene quedarse en prueba gratuita:** es un tope duro. Si algo queda encendido por error, no hay cargo.
- **Cuándo reconsiderarlo:** solo si un apply falla por una restricción propia de la prueba gratuita (por ejemplo Cloud SQL en alta disponibilidad; HYPOTHESIS que no ocurre). El "Activate" lo puede hacer el usuario (es `billing.admin`), pero la tarjeta es del compañero: se le consulta antes.

La documentación del repositorio dice en varios sitios que hace falta facturación "de pago" (`README.md:26`, `:148`; guía `:10`, `:50-52`; runbook 01 `:6`, `:29-30`, `:54`; `docs/pipeline.md:700`). Se corrige en el PR de la fase 1.

---

## 2. Fases y pasos

Convenciones: **[GCP]** o **[GitHub]** = cambio que se muestra antes con costo y efecto y espera el sí del usuario, un sí por paso. `<ID>` = ID del proyecto. `<fuera>` = carpeta fuera del repositorio para tfvars, JSON, evidencia y video. Todas las duraciones son estimación; nunca se ha medido nada (punto 10).

### Fase 0. Decisiones y datos (hoy, 30 a 45 min, sin cambios en GCP)

| # | Paso | Quién | Verificación |
|---|---|---|---|
| 0.1 | Responder las decisiones de la sección 4 | Usuario | Anotadas en el PR de la fase 1 |
| 0.2 | Crédito restante y fecha de fin de la prueba: consola → Facturación → Créditos (el usuario es `billing.admin`) | Usuario | Captura fuera del repositorio. **Alto si queda menos del equivalente a 120 USD o vence antes del 4 dic** |
| 0.3 | Cuotas que faltaban: ya leídas por el revisor (`ROUTERS` 10, `VPN_TUNNELS` 10, `VPN_GATEWAYS` 5, `SECURITY_POLICY_CEVAL_RULES` 20). La moneda es MXN | Claude | Se agrega al punto 9 de los pendientes |
| 0.4 | Confirmar en Canvas la fecha de entrega y lo que se pide (backlog F1) | Usuario | — |

### Fase 1. Poner `main` al día antes de tocar GCP (hoy, 1.5 a 2 h)

Con `GCP_ENABLED` sin definir, integrar a `main` no toca GCP (`.github/workflows/apply.yml:46-48`). Por eso todo lo de código entra **antes** de encender el pipeline.

**1.1 Integrar las tres ramas locales pendientes, en serie.** Las dos `verif/` tocan `docs/pendientes-apply.md` y ninguna contiene a la otra, así que se integran una tras otra, resolviendo conflictos si los hay:
1. `fix/docs-incoherencias`. Toca un `terraform.tfvars.example`, así que su merge dispara `apply.yml`, que termina en verde sin hacer nada.
2. `verif/2026-11-25`.
3. `verif/2026-12-01`.

Las dos `verif/` solo cambian documentación y no disparan `apply.yml` (punto 144). Claude prepara; **[GitHub]** `git push` y `gh pr create`; el usuario integra.

**1.2 PR mínimo `fix/presupuesto-prueba-gratuita`**: solo lo que cambia comportamiento antes de `0-bootstrap`, es decir A10 (y A6 y A7 si se quiere; sección 3). El resto de la documentación (A1 a A5, A8, A9, A12) va en el PR-C, para no cargar el día. Antes de proponerlo, desde `gcp-datacenter/`:

```bash
bash scripts/check.sh stages/0-bootstrap     # piloto corto, unos minutos
bash scripts/check.sh                        # completo: más de 10 min (57 objetivos); se avisa antes de lanzarlo
bash scripts/policy-check.sh
bash scripts/selftest.sh
bash scripts/docs.sh --check                 # si cambió una descripción: bash scripts/docs.sh
```

En Windows, `export CHECKOV_CMD="uvx --from checkov python -m checkov.main"` si falla el lanzador (`README.md:303-305`).

Verificación: `pr.yml` en verde en el PR (cierra el punto 51 para la parte sin GCP). Alto: una comprobación en rojo.

**1.3 [GitHub], obligatorio antes de cargar las variables mientras el repositorio sea público:** Settings → Actions → General → exigir aprobación para flujos de PR de **todos** los colaboradores externos (hoy está en `first_time_contributors`). Dependabot está activo: no integrar sus PR mientras `GCP_ENABLED=true`. Además, `gh workflow disable terratest.yml` (con `GCP_ENABLED=true` su trabajo nocturno falla cada noche por variables que no existen, `.github/workflows/terratest.yml:48-49`, `:113-115`, `:152-168`; solo es ruido rojo). Lo hace el usuario.

### Fase 2. Pilotos y `0-bootstrap` (hoy, 1 a 1.5 h; la única etapa manual; se graba)

**2.1 Sin pilotos de GCP.** Los dos pilotos del borrador se quitan:
- **Etiquetas:** un piloto con una etiqueta normal no prueba las `GCE_FIREWALL` con `purpose_data` de `modules/firewall/main.tf:25-37`. Lo que sí se sabe: `gcloud resource-manager tags keys list --parent=projects/<ID>` responde sin error. El punto 110 se resuelve en el apply del spoke de dev, que va antes de Cloud SQL, así que un fallo sale barato.
- **Presupuesto:** el usuario es `billing.admin` de la cuenta, así que tiene los permisos.

**2.2 Datos para el `terraform.tfvars`** (fuera de cámara): `gcloud billing projects describe <ID> --format="value(billingAccountName)"`. Se usa esa cuenta y no la de `gcloud billing accounts list`, que muestra dos con el mismo nombre (una cerrada).

**2.3 `terraform.tfvars` de `0-bootstrap`** (Claude lo redacta con el usuario; nunca se muestra en cámara ni se sube; `git status --short` no debe listarlo). Variables reales de `stages/0-bootstrap/variables.tf`:

| Variable | Valor |
|---|---|
| `project_id`, `billing_account` | Los reales |
| `prefix`, `name_suffix` | D4 |
| `primary_region`, `dr_region` | `us-central1`, `us-east4` (la regla `resource_locations` de Conftest las tiene fijas, backlog M20) |
| `github_repository` | `jadrianlg16/reto-banorte-gcp-terraform`, con esas mayúsculas y minúsculas exactas (`variables.tf:219-228`) |
| `github_repository_id`, `github_repository_owner_id` | `gh api repos/jadrianlg16/reto-banorte-gcp-terraform --jq '.id, .owner.id'`, entre comillas |
| `state_bucket_location` | `US` (D5) |
| `budget_amount` | D6, **en MXN** (la moneda de la cuenta, `variables.tf:264-266`) |
| `enable_deny_policy` | `false` |
| `enable_protection_tags` | `false` (D7) |
| `onprem_dns_vm` | `false` ahora; `true` solo en la fase 6 |
| `labels` | `app`, `owner`, `cost_center` en minúsculas |

**2.4 Plan sin grabar, como ensayo (sin costo).**

```bash
cd stages/0-bootstrap
cp backend_override.tf.example backend_override.tf
terraform init
terraform plan -out=tfplan
```

Claude revisa el plan contra la lista del runbook 01, paso 5 (`docs/runbooks/01-arranque-etapa-0.md:181-207`): nueve cuentas, cuatro roles personalizados, pool y proveedor de WIF, ningún `google_iam_deny_policy`, ninguna etiqueta. Cierra el punto 22.

**2.5 Apply grabado [GCP].** Costo: centavos al mes (`estimacion-de-costos.md:328-334`). Duración estimada 5 a 15 min (habilita unas 37 APIs, `main.tf:31-72`). Arranca la grabación 1 (sección 7), luego:

```bash
set -o pipefail
MASK='s/[A-F0-9]{6}-[A-F0-9]{6}-[A-F0-9]{6}/XXXXXX-XXXXXX-XXXXXX/g'
terraform plan -out=tfplan 2>&1 | sed -uE "$MASK"
terraform apply tfplan 2>&1 | sed -uE "$MASK"
```

El filtro tapa la cuenta de facturación, que aparece en el presupuesto y en su ID. Las opciones del comando:
- `pipefail` conserva el código de salida de Terraform, que sin ella sería el de `sed`;
- `sed -u` hace que la salida no llegue en bloques.

Fallos previsibles, todos recuperables repitiendo `plan` y `apply` con el estado local: permiso del agente de Cloud Storage sobre la llave (runbook 01, `:209-211`); el agente de GKE aún no existe al dar `tagUser` (`main.tf:153-155`); agentes de servicio (punto 94). Si el apply queda a medias en cámara, se sigue grabando y en la edición se usa el plan y el resultado final (`docs/plan-presentacion-final.md:134-136`).

**2.6 Migrar el estado y sacar salidas** (runbook 01, pasos 6 y 7; sigue la grabación hasta `terraform state list`):

```bash
STATE_BUCKET="$(terraform output -raw state_bucket)"
rm backend_override.tf
terraform init -migrate-state -backend-config="bucket=${STATE_BUCKET}"   # responder yes
terraform state list | head
gcloud storage ls "gs://${STATE_BUCKET}/0-bootstrap/"
terraform plan -detailed-exitcode | sed -E "$MASK"                        # 0: sin cambios
rm terraform.tfstate terraform.tfstate.backup tfplan
```

Cierra: puntos 13, 22, 33, 94, 95, 96 y 147 (parte de `0-bootstrap`); el 93 ya quedó como "Falló". Los 90 a 92 quedan sin objeto si se elige `enable_protection_tags = false` (se anota así). Verificación del runbook 01, sección "Verificación" (`:352-382`), sin el comando de la política de denegación.

Reversión: `0-bootstrap` no se destruye (runbook 01, `:397-402`); un error se corrige y se vuelve a aplicar.

**2.7 Security Command Center, fuera de cámara, 10 min [GCP], sin cargo en Standard.** Se activa justo después de `0-bootstrap`, que ya habilita `securitycenter.googleapis.com` (`stages/0-bootstrap/main.tf:50`). `docs/cumplimiento-cis.md:365-366` lo pide antes de `1-base`, y así hay hallazgos que revisar el 2 dic. HYPOTHESIS fuerte: que la activación por proyecto funcione sin organización. Si no funciona, se registra "Falló el ..." en los puntos 2 y 23 y el criterio de SCC queda como en la fase 6.5.

### Fase 3. GitHub: variables (hoy, 20 a 30 min, fuera de cámara)

**3.1 `GCP_TFVARS_JSON`** en `<fuera>/tfvars-ci.json`. Esqueleto de la primera ejecución (sin cómputo), con los nombres reales de las variables. Los correos van a aparecer en los registros públicos de Actions (el plan los imprime): usar una cuenta dedicada del equipo (D8), no correos personales.

```json
{
  "common": { "project_id": "<ID>", "prefix": "<prefix>", "state_bucket": "<state_bucket>" },
  "stages/1-base": {
    "name_suffix": "<sufijo>",
    "security_alert_email": "<correo-equipo>",
    "essential_contacts": { "<correo-equipo>": ["LEGAL", "SECURITY", "SUSPENSION", "TECHNICAL"] },
    "groups": {},
    "dr_environments": []
  },
  "stages/2-networks": {
    "enable_vpn_dr": false,
    "onprem_dns_domain": "<dominio-onprem-con-punto-final>",
    "labels": { "app": "network", "owner": "<equipo>", "cost_center": "<cc>" }
  },
  "stages/2-networks/envs/dev":  { "onprem_dns_domain": "<igual>", "labels": { "app": "network", "owner": "<equipo>", "cost_center": "<cc>" } },
  "stages/2-networks/envs/qa":   { "onprem_dns_domain": "<igual>", "labels": { "app": "network", "owner": "<equipo>", "cost_center": "<cc>" } },
  "stages/2-networks/envs/prod": { "enable_dr": false, "onprem_dns_domain": "<igual>", "labels": { "app": "network", "owner": "<equipo>", "cost_center": "<cc>" } },
  "stages/3-workloads/envs/dev": {
    "enable_cloud_run": false, "cloud_run_image": null, "enable_backup": false,
    "bucket_name_suffix": "-<sufijo>",
    "off_hours_shutdown": { "enabled": false },
    "domain_names": ["<dominio-dev>"], "notification_emails": ["<correo-equipo>"]
  },
  "stages/3-workloads/envs/qa": {
    "enable_cloud_run": false, "cloud_run_image": null, "enable_mig": false, "mig_image": null,
    "enable_memorystore": false, "enable_backup": false, "lb_backend_paths": {},
    "bucket_name_suffix": "-<sufijo>",
    "off_hours_shutdown": { "enabled": false },
    "domain_names": ["<dominio-qa>"], "notification_emails": ["<correo-equipo>"]
  },
  "stages/3-workloads/envs/prod": {
    "enable_dr": false, "enable_gke": false, "gke_authenticator_security_group": null, "gke_node_pools": {},
    "enable_mig": false, "mig_image": null, "enable_cloud_run": false, "cloud_run_image": null,
    "enable_filestore": false, "enable_memorystore": false,
    "enable_internal_lb": false, "internal_domain_names": [],
    "enable_backup": false, "lb_backend_paths": {},
    "bucket_name_suffix": "-<sufijo>",
    "domain_names": ["<dominio-prod>"], "notification_emails": ["<correo-equipo>"]
  }
}
```

Dos diferencias con el esqueleto de la guía (sección D.3 y F): `lb_backend_paths: {}` en qa y prod y `gke_node_pools: {}` en prod. Los ejemplos traen `lb_backend_paths = { mig = [...] }` y un pool de GKE (`stages/3-workloads/envs/qa/terraform.tfvars.example:49-51`, `prod/…:43-49`, `:78-80`), y las pruebas que cubren la ejecución sin cómputo los vacían (`stages/3-workloads/envs/prod/tests/*.tftest.hcl:889-910`, `:936-948`). HYPOTHESIS: que sin vaciarlos el plan falle; se pone igual, no cuesta nada. `domain_names` es obligatorio aunque no haya balanceador (`variables.tf:589-600`).

**Piloto del JSON, sin GCP, segundos** (sobre una copia del repositorio, porque el script escribe `terraform.tfvars` en la raíz):

```bash
for R in stages/1-base stages/2-networks stages/2-networks/envs/{dev,qa,prod} stages/3-workloads/envs/{dev,qa,prod}; do
  TFVARS_JSON="$(cat <fuera>/tfvars-ci.json)" python3 scripts/root-tfvars.py "$R" || echo "FALLA $R"
done
```

Debe salir con 0 en las ocho raíces (`scripts/root-tfvars.py:15-29`).

**3.2 Variables de repositorio [GitHub]** (un sí para el bloque; guía, sección D.2). Sin costo. Desde `gcp-datacenter/`:

```bash
B=stages/0-bootstrap
gh variable set GCP_STATE_BUCKET --body "$(terraform -chdir=$B output -raw state_bucket)"
gh variable set GCP_WORKLOAD_IDENTITY_PROVIDER --body "$(terraform -chdir=$B output -raw workload_identity_provider)"
gh variable set GCP_AUDIT_SERVICE_ACCOUNT --body "$(terraform -chdir=$B output -raw read_service_account)"
gh variable set GCP_STAGE_SERVICE_ACCOUNTS --body "$(terraform -chdir=$B output -json stage_service_accounts)"
gh variable set GCP_TFVARS_JSON < <fuera>/tfvars-ci.json
```

Solo de repositorio, nunca de entorno (`docs/pipeline.md:662-669`). `GCP_ENABLED` todavía no.

### Fase 4. Primera ejecución de `apply.yml` (hoy por la noche; se graba)

**Qué es:** la cadena completa sin cómputo: `1-base` → hub → spoke y cargas de dev → prueba de humo → qa → prod. Está pensada para salir entera en verde (no es la rebanada de la guía, que termina en rojo en `prod / 2-networks` a propósito). Sirve a la vez de piloto: el primer trabajo, `1-base`, tarda pocos minutos y prueba WIF, el estado por prefijo y los roles; si falla, la cadena se detiene sola antes de crear nada caro.

**Estimación:** 90 a 150 min en total (HYPOTHESIS; domina Cloud SQL, tres instancias, una en alta disponibilidad). Costo desde que termina: unos 15 USD/día (B sin balanceadores). Ajustes clave: `GCP_DISABLED_ENVS` sin definir, sin revisores en los entornos (no hay pausas), un solo apply a la vez (`apply.yml:84-86`).

**[GitHub]/[GCP]**, con la grabación 2 corriendo:

```bash
gh variable set GCP_ENABLED --body "true"       # fuera de cámara
gh workflow run apply.yml --ref main            # en cámara; imprime la URL de la ejecución
RUN_ID=<número al final de esa URL>             # o: gh run list --workflow=apply.yml --event workflow_dispatch -L1 --json databaseId --jq '.[0].databaseId', unos segundos después
gh run watch "$RUN_ID" -i 30 --exit-status
```

Se usa el ID de la URL, y no `gh run list -L1` justo después del lanzamiento, porque esa lista puede devolver la ejecución anterior (por ejemplo, la del merge del PR mínimo), y el `watch` saldría al instante, en cámara. El intervalo de 30 s evita gastar el límite de la API en una espera de dos horas (HYPOTHESIS).

**Si falla** (guía, sección E.2):
- `plan <raíz>` o la prueba de humo: no cambió nada; corregir y "Re-run failed jobs".
- `apply <raíz>` a medias: corregir y lanzar `apply.yml` de nuevo; las raíces al día dan "sin cambios".
- Corrección de código: rama `fix/<tema>` con PR; el merge trae su propia ejecución.
- La prueba de humo puede fallar en la comprobación dev → on-premises aunque la ruta exista (punto 50): revisar la traza y, con el sí del usuario, relanzar con `-f omitir_prueba_de_humo=true`; queda registrado en el resumen.
- **Alto y consulta al usuario** si el error es de cuota, de una restricción de la prueba gratuita o del punto 110.

**Cierra:** criterio "despliegue limpio"; puntos 1, 10, 48, 50, 55, 57, 97, 98, 100, 103, 105, 110, 111, 112, 117, 123, 124, 131, 146, 147 y 156, cada uno con su línea "Verificado el ..." o "Falló el ...". Se mide el tiempo de cada raíz.

### Fase 5. Segunda ejecución: Cloud Run, balanceador y Cloud Armor en dev y prod (2 dic por la mañana, 1 a 1.5 h; se graba)

**5.1 Imagen de prueba en los repositorios de dev y prod** (paso manual que la guía ya admite, sección E.3; HYPOTHESIS: que `owner` pueda publicar). Sin costo apreciable. qa se queda sin Cloud Run por la cuota de reglas de Cloud Armor (sección 1.1).

```bash
gcloud auth configure-docker us-docker.pkg.dev
docker pull us-docker.pkg.dev/cloudrun/container/hello
for E in dev prod; do
  docker tag us-docker.pkg.dev/cloudrun/container/hello "us-docker.pkg.dev/<ID>/<prefix>-$E-app/hello:1.0.0"
  docker push "us-docker.pkg.dev/<ID>/<prefix>-$E-app/hello:1.0.0"
done
```

**5.2 [GitHub]** `GCP_TFVARS_JSON`: en las llaves de dev y prod de `3-workloads`, `"enable_cloud_run": true` y `"cloud_run_image": "us-docker.pkg.dev/<ID>/<prefix>-<env>-app/hello:1.0.0"`. qa se queda con `false` y `null`. Piloto del JSON como en 3.1. Luego `gh workflow run apply.yml --ref main` con el seguimiento por ID de la fase 4. Estimación 30 a 50 min; suma unos 2.4 USD/día (dos balanceadores con Cloud Armor).

**5.3 Certificado y dominio (D9).** El certificado administrado solo pasa a ACTIVE cuando el dominio apunta a la IP del balanceador, y puede tardar hasta 60 min (`modules/load-balancer/main.tf:187-188`). La IP sale de `lb_ip_address` de cada raíz. Mientras no haya dominio real, la verificación de disponibilidad falla y manda correos al canal: es esperado.

**Cierra:** puntos 16, 41, 42, 53 y lo de Cloud Armor. Con dos políticas, la cuota de reglas con expresión queda en 20 de 20. Si aun así falla, se deja el balanceador solo en dev.

### Fase 6. Verificación de criterios y escenas (2 dic, 3 a 4 h)

| Orden | Qué | Quién y cómo | Cierra |
|---|---|---|---|
| 6.1 | `drift.yml` **[GitHub]**: `gh workflow run drift.yml --ref main`. 15 a 25 min, sin costo | Usuario lanza; Claude lee el resultado | Criterios "segundo plan sin cambios" y "cero recursos a mano"; puntos 11, 49, 60, 118, 142. Si el trabajo de recursos no administrados lista algo que creó Google o la imagen, PR a `scripts/unmanaged-allowlist.txt` con su motivo (runbook 05); ese merge dispara `apply.yml`, que debe dar "sin cambios" en todo |
| 6.2 | Recorrido por la consola, grabación 3 | Usuario | Segunda parte del video |
| 6.3 | PR de prueba que viola una política (IP pública en Cloud SQL de dev o un miembro `user:`), desde una rama `fix/prueba-politica`. No se integra | Claude prepara, **[GitHub]** `git push` y PR | Criterio "el pipeline bloquea un PR"; punto 51. Con `main` sin protección, lo demostrado es que la comprobación sale en rojo, no que GitHub impida el merge: se dice así en el video y se anota en el punto 12 |
| 6.4 | **Opcional (D10):** VM DNS y MIG de prod. `onprem_dns_vm = true` en `stages/0-bootstrap/terraform.tfvars` y apply a mano **[GCP]**; en el JSON, `"onprem_dns_vm": true` en `stages/2-networks` y en prod `"enable_mig": true`, `"mig_image": "projects/debian-cloud/global/images/family/debian-12"`, `"mig_min_replicas": 1`, `"mig_max_replicas": 1`; `apply.yml`. Después, Connectivity Test de prod a `onprem-sim` y `dig dns.<onprem_dns_domain>` desde la VM por IAP | Usuario; 1 a 1.5 h; unos 2 USD/día | Criterio "VM de prod alcanza on-premises"; puntos 6, 7, 36, 128 a 130. HYPOTHESIS: que una Debian sin aplicación deje sano el MIG (la comprobación de salud pide `/healthz` en el puerto 80, `modules/compute-mig/variables.tf:236-241`; puede reciclar las VM; desde el PR #18 el guion de arranque del MIG sirve esa ruta, punto 162 de los pendientes) y que `owner` alcance para entrar por IAP. Si se complica más de una hora, se abandona. **Evidencia intermedia sin cómputo:** una Connectivity Test de prod a `onprem-sim` desde una IP de la subred de prod, creada y borrada en el momento con el sí del usuario (como hace la prueba de humo, `tests/e2e/connectivity_test.go:234-239`). Prueba la ruta de prod, no "resuelve su DNS" |
| 6.5 | SCC: revisar los hallazgos, si en la fase 2.7 se pudo activar | Usuario | Puntos 2 y 23. Si no se pudo activar, el criterio queda "no evaluable en este proyecto" y la evidencia son checkov en cada PR y los comandos de `docs/cumplimiento-cis.md` §6, punto 4 (`:386-396`), que sí se corren y se guardan |
| 6.6 | Destroy de dev, grabado (escena 7) **[GitHub]/[GCP]**: | Usuario | Criterio "destroy de dev sin huérfanos"; puntos 11, 85, 89, 143 |

```bash
gh variable set GCP_DISABLED_ENVS --body "dev"
gh workflow run destroy.yml --ref main -f entorno=dev -f confirmacion=dev   # imprime la URL
gh run watch <id-de-esa-URL> -i 30 --exit-status
```

Estimación 20 a 40 min (la búsqueda de huérfanos reintenta hasta 3 veces con 5 min entre una y otra, punto 85). Con `enable_backup = false` no interviene la bóveda. **No se lanza el segundo destroy con `incluir_red=true` antes de presentar**: dejaría el spoke a medio destruir y una ejecución en rojo la víspera de la entrega. Si se quiere registrar el punto 87 (Private Service Access), se hace en la fase 8, justo antes de borrar el proyecto.

Hacer 6.6 **después** de grabar la consola (6.2): el recorrido enseña dev.

| 6.7 | Registros: una línea "Verificado el 2026-12-0X con `<comando>`: ..." o "Falló el ..." bajo cada punto comprobado; actualizar la tabla de criterios del README y el backlog | Claude, en `verif/2026-12-02`, PR de solo documentación | Backlog G17, T3 |

**Criterios que no se cierran y cómo se entregan:**

- **Simulacro de DR dentro del RTO:** no se ejecuta. Costaría unos 12.35 USD/día más (réplica 229.77 y VPN de DR 146.00 USD/mes, `estimacion-de-costos.md:422-423`) y medio día de trabajo con el runbook 04. Va en la columna "diseñado y sin medir" de la lámina 12.
- **SCC:** según 6.5.
- **Apagado fuera de horario, GKE, Terratest:** fuera de alcance; quedan como pendientes abiertos con la razón (sin dominio, sin proyecto de pruebas, sin tiempo).

### Fase 7. Evidencia, documentos y video (2 y 3 dic)

1. **Evidencia fuera del repositorio** (`<fuera>/evidencia/`): enlaces y capturas de las ejecuciones de `apply`, `drift`, `destroy` y del PR bloqueado; `gh run view <id> --log > <archivo>` de cada una; salidas de los comandos de verificación; capturas de Facturación con el costo real si ya aparece (puede tardar un día, HYPOTHESIS de `plan-presentacion-final.md:139`).
2. **PR de documentación final** (sección 3, PR-C).
3. **Video:** edición de 4 a 6 min con las escenas de `plan-presentacion-final.md:88-97`, voz y subtítulos; revisión cuadro por cuadro por una segunda persona.
4. **Entregables fuera de este repositorio** (backlog F2, F4, F6): memoria, resumen ejecutivo y presentación con lo medido (tiempo de despliegue por raíz, costo estimado y real, puntos verificados) separado de lo diseñado. El video no dice "menos de 90 minutos" si la medición no lo da (lámina 3).
5. **Backlog que falta repasar:**
   - D2 y D3: tarjetas del equipo y decisiones de la presentación;
   - D10: `CODEOWNERS` con `@PENDIENTE-*`;
   - F3: diagramas;
   - F8: subir a Canvas.

### Fase 8. Desmontaje y repositorio privado (3 dic, después de presentar; 1 h)

Movida al viernes 4 dic por decisión del dueño del 2026-12-02 (enmienda a D14): queda crédito, así
que qa, prod, el hub y `1-base` siguen encendidos hasta ese día.

**Hecha el 2026-12-03 a las 23:17**, un día antes, por decisión del dueño. Aplica a los dos
proyectos: el del 2 dic y el nuevo del 3 dic.

- **8.3 y 8.4, hechos.** La facturación se desvinculó *antes* de cerrar, como recomienda Google
  ([delete-restore-projects](https://cloud.google.com/resource-manager/docs/delete-restore-projects)).
  Esa página también resuelve la HYPOTHESIS de 8.4: "Shutting down a project stops all billing and
  resource usage". No hubo gravámenes (`gcloud alpha resource-manager liens list`: 0 en los dos).
- **8.1 y 8.2, no se hicieron.** No hubo destroy de qa (8.1), y tampoco se copiaron los estados ni
  los logs (8.2). Los proyectos se pueden restaurar 30 días, y los buckets quizá solo 7.
- **8.5, no se hizo.** Variables y registros siguen igual.
- **8.6, no.** El dueño decidió dejar el repositorio público.
- **8.7.** Lo cubre el PR `fix/cierre-2026-12-03`, que también sube la entrega final a
  `entregas/final/`, sin los videos.

El detalle está en `despliegue-prueba-gratuita.md` §3 y en el backlog, G20.

| # | Paso | Quién | Nota |
|---|---|---|---|
| 8.1 | **[GitHub]** `gh variable set GCP_DISABLED_ENVS --body "dev,qa"`; `gh workflow run destroy.yml --ref main -f entorno=qa -f confirmacion=qa` | Usuario | Opcional si se va a borrar el proyecto enseguida; suma evidencia |
| 8.2 | Copia de evidencia que vive en el proyecto: `gcloud storage cp -r gs://<state_bucket> <fuera>/estado/` y una muestra del bucket de logs. Los estados no se suben a ningún lado y **llevan secretos** (el del hub guarda el secreto de la VPN, punto 122): carpeta no sincronizada, y se borran después de la entrega | Usuario | Antes de 8.4 |
| 8.3 | **[GitHub]** `gh variable set GCP_ENABLED --body "false"` | Usuario | Desde aquí ningún flujo toca GCP |
| 8.4 | **[GCP]** `gcloud projects delete <ID>` | Usuario (es `owner`) | Única forma de quitar prod, el hub, `1-base` y la etapa 0: prod exige `deletion_protection = true` (`stages/3-workloads/envs/prod/variables.tf:190-199`) y no tiene flujo de destroy. El proyecto se elimina del todo a los 30 días; que deje de consumir crédito al cerrarlo es HYPOTHESIS (guía, sección I). Comprobar al día siguiente en Facturación. Si aparece un gravamen, revisarlo en la consola (`gcloud alpha` no está instalado; instalarlo es un cambio que aprueba el usuario). Después de borrar, **desvincular la facturación** del proyecto (backlog G20) |
| 8.5 | **[GitHub]** borrar las variables (`gh variable delete ...`) y, si se quiere, los registros (`gh run delete`) | Usuario | Los registros dejan de ser públicos al pasar a privado |
| 8.6 | **[GitHub]** `gh repo edit jadrianlg16/reto-banorte-gcp-terraform --visibility private --accept-visibility-change-consequences` | Usuario | Solo después de 8.3: en privado con GitHub Free las reglas de los entornos dejan de valer (guía, `:163-168`) |
| 8.7 | PR final: "Estado" del README y de la guía, backlog G20 cerrado, `CLAUDE.md` de vuelta a "privado" sin excepción | Claude | Docs |

Si el equipo quiere conservar el proyecto para la sesión de preguntas, 8.4 se pospone: cada día extra cuesta unos 21 USD de crédito (unos 13 sin dev).

---

## 3. Cambios de código y de documentación (cada uno, rama y PR)

### PR-A: cambios de documentación y código por el proyecto sin organización y la prueba gratuita

**Reparto por la revisión:**
- **Antes de `0-bootstrap`**, en el PR mínimo `fix/presupuesto-prueba-gratuita` de la fase 1.2: solo A10, que cambia comportamiento (y A6 y A7 si se quiere).
- **En el PR-C**, junto con los registros: A1 a A5, A8, A9 y A12.
- **A11** (`CLAUDE.md`) es decisión del usuario y va aparte.

Hallazgos comprobados en los archivos:

| # | Archivo y línea | Cambio |
|---|---|---|
| A1 | `docs/runbooks/01-arranque-etapa-0.md:36`, `:81-88`, `:169`, `:370-378` | Deny Admin no se puede dar en un proyecto sin organización (punto 93, "Falló el 2026-12-01"): quitar el comando `add-iam-policy-binding`, dejar `enable_deny_policy = false` como el camino sin organización, y cambiar las dos referencias a "punto 32" (obsoleto) por "punto 93" |
| A2 | `docs/guia-colaborador-gcp.md:129-135` | Mismo cambio; hoy dice las dos banderas en `true` |
| A3 | `README.md:51-54`, `:159-160`; `stages/0-bootstrap/README.md:119`, `:128-129`, `:168`; `stages/0-bootstrap/providers.tf:2`; `docs/CONTRATO.md:592`; `docs/adr/0023-…md:139` | Lo mismo: el rol solo existe con organización |
| A4 | `docs/adr/0029-un-solo-proyecto.md:339-385` (§5) y §9 | Enmienda con fecha: sin organización no hay política de denegación; se pierden las cuatro reglas, también la que impedía a todos crear llaves de cuentas de servicio y la de valores de secretos. Riesgo aceptado, con lo que queda (roles condicionados, Conftest `service_account_key` solo sobre Terraform) |
| A5 | `docs/cumplimiento-cis.md:89` (control 1.5) y `docs/backlog.md:149` (M28) | Ajustar a la enmienda |
| A6 | `stages/0-bootstrap/terraform.tfvars.example:33-35` | Comentario: "sin organización, `enable_deny_policy = false`" |
| A7 | `stages/0-bootstrap/variables.tf:295` | Solo el texto de la descripción ("exige organización"), en la misma línea para no mover las citas `archivo:línea` de la documentación; después `bash scripts/docs.sh`. El valor por defecto no cambia: las pruebas lo usan (`tests/0-bootstrap.tftest.hcl:411-476`) y el caso `false` ya está probado (`:619-624`) |
| A8 | `README.md:26`, `:148`; guía `:10`, `:50-52`, `:551`; runbook 01 `:6`, `:29-30`, `:54`; `docs/pipeline.md:700` | "Facturación de pago" pasa a "con facturación; la prueba gratuita sirve para el despliegue mínimo y no admite aumentos de cuota", con la tabla de cuotas de la sección 1.1 en el punto 9 |
| A9 | Guía, secciones D.3 y F | Agregar `lb_backend_paths: {}` (qa y prod) y `gke_node_pools: {}` (prod) al JSON sin cómputo; `enable_backup = false` también en prod si el proyecto se va a borrar (gravamen del punto 86) |
| A10 | `stages/0-bootstrap/main.tf:283` | **Decisión D6b.** `INCLUDE_ALL_CREDITS` hace que el presupuesto mida el costo ya descontado el crédito; en prueba gratuita ese costo es cero y las alertas no sonarían (HYPOTHESIS: comportamiento según la documentación de presupuestos, no comprobado aquí). Propuesta: `EXCLUDE_ALL_CREDITS`, en la misma línea, y ajustar la prueba si lo afirma |
| A11 | `CLAUDE.md:22` y guía `:25-27` | **Decisión D1.** Hoy dice "privado y se queda así", y el repositorio es público desde el 25 nov. Texto propuesto: privado, con la excepción temporal y fechada, sus condiciones (nada sensible en commits ni en registros de Actions) y el paso de regreso. `CLAUDE.md` lo cambia el usuario o lo aprueba expresamente |
| A12 | `docs/guia-colaborador-gcp.md:515-524` y `docs/plan-presentacion-final.md:79-83`, `:132-136` | Conciliar con la sección 7 de este plan: la primera ejecución se graba y está pensada para salir en verde; si no, se usa la primera ejecución completa en verde |

(La alternativa `enable_budget` del borrador se quita: el usuario es `billing.admin` de la cuenta.)

### PR-B, durante el despliegue (solo si aparecen)

- `scripts/unmanaged-allowlist.txt`: reglas nuevas con su motivo (fase 6.1).
- `stages/0-bootstrap/service_accounts.tf`: un rol de lectura que le falte a `tf-read` o un rol que le falte a una cuenta de raíz (puntos 50 y 97); lo aplica el usuario a mano.
- `tests/e2e/`: causas admitidas de la traza hacia on-premises (punto 50).
- Lo que tumbe el punto 110 o la cuota de reglas de Cloud Armor.

Cada uno con las cuatro revisiones locales antes de proponerlo. Un merge de código dispara `apply.yml`.

### PR-C `verif/2026-12-02` y cierre (solo documentación)

- `docs/pendientes-apply.md`: registros de cada punto; conteos del encabezado (`:53-60`) recalculados con sus comandos.
- `README.md:9-11` ("Estado") y tabla de criterios (`:359-373`): qué quedó verificado, con fecha y comando.
- `docs/backlog.md`: D7, D8, G1 a G10, G15, G17, G20 con fecha y evidencia; fecha del encabezado.
- `docs/estimacion-de-costos.md`: una nota con el costo real observado frente a la estimación, si Facturación ya lo muestra.
- Runbook 01, encabezado (`:11-13`): ya no es "nada de esto se ha ejecutado".

---

## 4. Decisiones del usuario, con recomendación

| # | Decisión | Recomendación |
|---|---|---|
| D1 | Repositorio público temporal frente a la regla de `CLAUDE.md` | Mantenerlo público solo hasta la fase 8 y dejar la excepción escrita y fechada en `CLAUDE.md` (A11). La otra salida es GitHub Pro en la cuenta del dueño, que permite entornos en privado (`docs/pipeline.md:813-819`); es una compra que hace el usuario |
| D2 | Crédito y vigencia de la prueba | No empezar la fase 2 sin el dato; lo mira el usuario en Facturación → Créditos (es `billing.admin`) |
| D3 | Entorno que lleva balanceador además de dev | **prod**. Es el entorno que cuenta la historia de "producción" en el video; la cuota de reglas de Cloud Armor (20) solo deja dos políticas |
| D4 | `prefix` y sufijos | `bnt` (coincide con ejemplos, diagramas y pruebas) y un sufijo corto propio del equipo en los cuatro lugares con nombre global: `name_suffix` de `0-bootstrap` y de `1-base`, y `bucket_name_suffix` (con guion) en los tres `3-workloads`. Que los nombres estén tomados es HYPOTHESIS; evitarlo no cuesta nada |
| D5 | Ubicación del bucket de estado | `US` (valor por defecto, ADR 0022). No se cambia después y no hay razón para otra |
| D6 | `budget_amount` | **2000 (MXN)**, porque la cuenta está en pesos. Equivale a unos 100 USD (HYPOTHESIS: tipo de cambio de unos 18 a 20 MXN por USD; usar el del día). Con los umbrales por defecto avisa al 50, 75, 90 y 100 % (`variables.tf:275-279`), dentro del gasto esperado |
| D6b | `INCLUDE_ALL_CREDITS` | Cambiarlo (A10). Sin el cambio, vigilar Facturación → Informes a mano una vez al día |
| D7 | `enable_protection_tags` | `false` |
| D8 | Correos del equipo | Una cuenta de Google dedicada al proyecto (o un Google Group) para `security_alert_email`, `essential_contacts` y `notification_emails`: esos valores salen en los registros públicos de Actions. La misma cuenta sirve para el perfil limpio del navegador si se le da `roles/viewer` en el proyecto. Ese alta es un cambio en GCP que aprueba el usuario, y es un `user:` hecho a mano, contra la regla del README de dar lectura solo por grupos: se anota como excepción y se quita al terminar |
| D9 | Dominio del certificado | Si alguien del equipo tiene un dominio: tres registros A (`app-dev`, `app-qa`, `app`) hacia las IP de `lb_ip_address`. Si no: probar con nombres `<IP-con-guiones>.sslip.io` en una tercera ejecución (HYPOTHESIS: que Google emita certificados para ese dominio compartido). Último recurso: enseñar en la consola el balanceador, la política de Cloud Armor y el servicio, y `curl -I http://<IP>` con su redirección 301, diciendo que el certificado está en aprovisionamiento |
| D10 | Opcionales del video | Solo VM DNS y MIG de prod, y solo si el 2 dic a mediodía todo lo demás está en verde. GKE, DR, Filestore y Memorystore, no |
| D11 | Simulacro de DR | No hacerlo; entregarlo como diseñado y sin medir |
| D12 | Pasar a cuenta de pago | No |
| D13 | Protección de `main` y revisores | La decisión vigente es no ponerlos. Queda anotada en el punto 12; en el video se dice que el control mostrado es la comprobación en rojo |
| D14 | Final del proyecto | Borrarlo el 3 dic después de presentar. **Enmienda del 2026-12-02:** se borra el viernes 4 dic; hasta entonces siguen encendidos qa, prod, el hub y `1-base` (dev ya destruido) |
| D15 | Quién revisa el video cuadro por cuadro y quién edita | Dos personas distintas de quien grabó |

---

## 5. Riesgos y desconocidos

| # | Riesgo | Estado | Forma más barata de resolverlo |
|---|---|---|---|
| R1 | Crédito insuficiente o prueba por vencer | Desconocido | Facturación → Créditos (fase 0, el usuario) |
| R2 | Cloud Armor: la cuota de reglas con expresión (20) se llena con dos políticas | Comprobado (cuota leída) | Balanceador solo en dev y prod (D3); si falla, solo dev |
| R3 | Las etiquetas con padre proyecto no funcionan sin organización; bloquearía los spokes | HYPOTHESIS (puntos 90 y 110) | Piloto de 2 min (fase 2.1); lo que quede, en el apply del spoke de dev, antes de Cloud SQL |
| R4 | Cuotas no leídas: routers, VPN, peerings, reglas de Cloud Armor, Cloud SQL | HYPOTHESIS | `grep` de la fase 0.4 y la consola; después, el propio apply |
| R5 | Restricciones de la prueba gratuita que no están en la lista leída (alta disponibilidad de Cloud SQL, tope de vCPU) | HYPOTHESIS | El apply de prod; si falla, decidir entre quitar prod del video o activar la cuenta de pago |
| R6 | WIF: `job_workflow_ref` con SHA en vez de `@refs/heads/main` | HYPOTHESIS (punto 156) | El primer trabajo `apply 1-base`; falla al autenticar, sin crear nada. Arreglo en `stages/0-bootstrap/wif.tf` y apply a mano |
| R7 | `tf-read` no alcanza para refrescar algún recurso, o la huella del plan difiere entre cuentas | HYPOTHESIS (puntos 50, 48, 117) | El primer `plan` y el primer `apply` de cada raíz |
| R8 | La prueba de humo falla en la traza hacia `onprem-sim` | HYPOTHESIS (punto 50) | Ver la traza; `omitir_prueba_de_humo` como salida registrada |
| R9 | Publicar la imagen como `owner` no funciona, o Binary Authorization la rechaza | HYPOTHESIS (puntos 42 y 53) | `docker push` de la fase 5.1; si falla, `artifact_registry_publishers` en `1-base` |
| R10 | Certificado sin dominio | Conocido | D9 |
| R11 | Gravamen de Backup and DR impide borrar el proyecto | Citado en el punto 86 | `enable_backup = false` en los tres entornos desde la primera ejecución |
| R12 | El spoke no se puede destruir por la espera de Private Service Access | Documentado (punto 87) | No se resuelve; se registra y el proyecto se borra |
| R13 | Repositorio público: correos e identificadores en registros de Actions; `tf-read` la toma cualquier trabajo del repositorio y lee todos los estados (punto 122) | Conocido | Cuenta dedicada (D8), aprobación de flujos de externos (fase 1.3), volver a privado en cuanto termine |
| R14 | La primera ejecución falla en cámara | Probable en alguna raíz | Sección 7.4 |
| R15 | SCC no se activa sin organización | HYPOTHESIS | 10 min en la consola (fase 6.5) |
| R16 | Que cerrar el proyecto detenga el consumo de inmediato | HYPOTHESIS | Facturación → Informes al día siguiente |
| R17 | Dos días para todo | Cierto | Orden de la sección 6; los opcionales son lo primero que se cae |
| R18 | El presupuesto no avisa en prueba gratuita | HYPOTHESIS | A10, o revisión manual diaria |
| R19 | `drift.yml` diario (12:17 UTC, `.github/workflows/drift.yml:35-36`) marca en rojo por la lista de permitidos sin probar | Probable (punto 49) | Fase 6.1 |

---

## 6. Calendario y orden que gasta menos crédito

El gasto fuerte empieza cuando existe la primera instancia de Cloud SQL y los túneles de VPN. Todo lo que no necesita GCP va antes.

| Cuándo | Qué | Recursos encendidos | Gasto aproximado |
|---|---|---|---|
| 1 dic, tarde (2.5 a 3 h) | Fase 0 y fase 1: decisiones, crédito, PR-A, revisiones locales, OBS configurado y probado con una escena sin GCP (`bash scripts/check.sh --list`, escena 1 del guion) | Ninguno | 0 |
| 1 dic, noche (1 a 1.5 h) | Fase 2 (pilotos, `0-bootstrap` grabado) y fase 3 | Etapa 0 | centavos |
| 1 dic, noche (1.5 a 2.5 h, casi todo espera) | Fase 4: primera ejecución grabada | Sube hasta B sin balanceadores | unos 15 USD/día desde que termina |
| 2 dic, mañana (2 a 3 h) | Arreglos si los hubo; fase 5 (Cloud Run y balanceadores); dominio | B completo | 20.38 a 21.87 USD/día |
| 2 dic, mediodía y tarde (3 a 4 h) | Fase 6: drift, consola grabada, PR bloqueado, opcionales, destroy de dev grabado | B; menos dev al final | — |
| 2 dic, tarde y noche | PR-C, edición del video, ensayo de la presentación (backlog F7) | qa, prod y lo común | unos 13 USD/día |
| 3 dic | Margen, revisión del video, entrega; después, fase 8 | Cero al final | — |

Total encendido: 48 a 60 horas, 45 a 60 USD del escenario B, hasta 90 con opcionales y margen.

Reglas para no quemar crédito:

1. No poner `GCP_ENABLED = true` hasta que el JSON pase el piloto de `root-tfvars.py` en las ocho raíces.
2. No lanzar la primera ejecución si no hay dos horas seguidas para atenderla.
3. Los opcionales (fase 6.4) se encienden y se apagan el mismo día.
4. Si el 2 dic por la noche algo sigue en rojo, se entrega con lo que haya en verde y lo demás documentado como "Falló el ..."; no se alarga el proyecto encendido.
5. Si la entrega se mueve, se borra el proyecto igual el 3 dic, salvo decisión expresa del usuario.

---

## 7. Grabación

### 7.1 Configuración de OBS Studio 30.0.2 (una vez, sin GCP)

- **Video:** lienzo base y salida 1920×1080, 30 fps.
- **Salida → Grabación:** carpeta `<fuera>/video/bruto/`, fuera del repositorio y fuera de cualquier carpeta sincronizada. Formato MKV (si OBS o el equipo se cierra, el archivo no se pierde); al final, Archivo → Convertir grabaciones a MP4 para editar. Calidad alta con el codificador por hardware si existe, o x264.
- **Espacio en disco:** una ejecución de dos horas ocupa varios GB; dejar al menos 30 GB libres.
- **Audio:** micrófono y audio del escritorio desactivados; la voz se graba aparte.
- **Escenas:**
  - `Terminal`: fuente Captura de ventana sobre la ventana de Git Bash, no Captura de pantalla.
  - `Navegador`: Captura de ventana sobre una ventana del navegador de un perfil nuevo.
  - `Dividida` (opcional): terminal a la izquierda con `gh run watch` y navegador a la derecha con la página de la ejecución.

  Capturar ventanas y no la pantalla es lo que evita notificaciones, otras pestañas y el escritorio.
- **Terminal:** letra de 18 pt o más; antes de grabar, `export PS1='$ '` y `clear` (el indicador normal muestra el usuario y la ruta del equipo); título de la ventana neutro; entrar al repositorio antes de arrancar.
- **Navegador:** perfil nuevo sin marcadores ni extensiones, zoom al 125 %, una sola pestaña por ventana, sesión iniciada antes de grabar. En Windows, "No molestar" activado.
- El inicio y el fin de cada grabación son a mano (obs-websocket no está configurado): botón "Iniciar grabación" y "Detener grabación", o el atajo que se asigne en Ajustes → Atajos.
- **Ensayo de 2 min** con `bash scripts/check.sh --list`: revisar que el archivo se guarda, que el texto se lee y que no aparece nada fuera de la ventana. Ese ensayo ya es la escena 1.

### 7.2 Cuándo grabar y cuándo detener

| Grabación | Empieza | Termina | Archivo |
|---|---|---|---|
| 1. `0-bootstrap` (escena 0; ocurre una sola vez) | Con `terraform.tfvars` ya escrito y el editor cerrado, justo antes de `terraform plan ... \| sed` de la fase 2.5 | Después de `terraform state list \| head` y del `plan -detailed-exitcode` con 0 de la fase 2.6 | `01-bootstrap.mkv` |
| 2. Primera ejecución de `apply.yml` (escena 3) | Con `GCP_ENABLED` ya en `true` (se pone fuera de cámara), justo antes de `gh workflow run apply.yml --ref main` | Cuando `gh run watch` termina. Luego, sin cortar, pasar a la escena `Navegador` y enseñar la página de la ejecución con el grafo de trabajos y los resúmenes, sin abrir los registros de los pasos | `02-apply-1.mkv` |
| 2b. Segunda ejecución (Cloud Run y balanceadores) | Igual, en la fase 5.2 | Igual | `03-apply-2.mkv` |
| 3. Recorrido por la consola (escena 4) | Después de la segunda ejecución en verde y de `drift.yml` | Al terminar la lista | `04-consola.mkv` |
| 4. Deriva (escena 6), PR bloqueado (escena 2) y destroy de dev (escena 7) | Antes de cada `gh workflow run` o de abrir el PR | Al terminar cada uno | `05-…`, `06-…`, `07-…` |

Durante las esperas largas no se detiene la grabación: se acelera en la edición. No se usa la terminal grabada para nada más mientras tanto; cualquier otro comando va en otra ventana que OBS no captura.

Orden del recorrido por la consola (`docs/plan-presentacion-final.md:99-109`), unos segundos por pantalla: Redes de VPC (cinco redes, subredes y peerings del hub activos) → Cloud VPN y Cloud Router (túneles establecidos, sesiones BGP arriba) → Cloud Run y Balanceo de cargas con la política de Cloud Armor → Cloud SQL de dev (IP privada, sin IP pública) → Cloud KMS, Secret Manager (solo nombres) y Artifact Registry → Cloud Storage (estado y logs), políticas de alerta de Monitoring y una consulta en Logging → opcionales si se encendieron.

**La consulta de Logging se fija antes de grabar, y no lleva identidades.** Por ejemplo, `resource.type="cloud_run_revision"` o las peticiones del balanceador, sin expandir entradas. Una consulta sin filtro muestra registros de auditoría con el `principalEmail` del usuario, porque `1-base` enciende la auditoría de acceso a datos (`stages/1-base/main.tf:58-76`).

### 7.3 Lo que nunca debe salir y cómo evitarlo

| Qué | Dónde aparece | Cómo se evita al grabar | Si aparece, en la edición |
|---|---|---|---|
| ID de la cuenta de facturación | Plan y apply de `0-bootstrap` (presupuesto y su ID), `terraform.tfvars`, página de Facturación | Filtro `sed` de la fase 2.5; pilotos del presupuesto fuera de cámara; no abrir Facturación ni Presupuestos | Recorte del tramo o desenfoque con seguimiento |
| Tokens y credenciales | `gcloud auth print-access-token`, inicio de sesión de `gcloud` y `gh` | Sesiones iniciadas antes de grabar; ningún comando `auth` en cámara | Cortar el tramo entero; si se vio un token, además revocarlo |
| `terraform.tfvars` | Editor, `cat`, `git diff` | Nunca `cat` ni abrirlo con la grabación corriendo; editor cerrado; solo `git status --short` | Cortar |
| `GCP_TFVARS_JSON` | `gh variable list`, `gh variable get`, página de variables, el archivo en `<fuera>` | Las variables se cargan en la fase 3, sin grabar; en cámara solo `gh workflow run` y `gh run watch` | Cortar |
| Correo de la cuenta | Avatar y menú de la consola, `gcloud auth list`, `gcloud config list`, indicador de la terminal | No pasar el cursor por el avatar ni abrir ese menú; `PS1` neutro; esos dos comandos nunca en cámara; de preferencia, la cuenta dedicada (D8) | Desenfoque fijo sobre la esquina superior derecha de la consola durante todo el recorrido |
| Miembros `user:` y `group:` | Página de IAM, registros del plan de `1-base` y de `0-bootstrap` en Actions, contactos esenciales, canales de notificación de Monitoring | No abrir IAM, Contactos esenciales ni Canales de notificación; en Actions, solo el grafo y los resúmenes (traen direcciones de recursos y la línea "Plan:", no valores) | Desenfoque o corte |
| Correo en registros de auditoría | Explorador de registros de Logging (`principalEmail`) | Consulta fija sin identidades (`resource.type="cloud_run_revision"`), sin expandir entradas | Desenfoque o corte |
| Página de variables del repositorio | Settings → Secrets and variables | No se entra a Settings en ninguna grabación | Cortar |
| Otras pestañas, marcadores, notificaciones | Navegador y escritorio | Captura de ventana, perfil limpio, "No molestar" | Recorte del encuadre |

Edición: Clipchamp alcanza para cortes y cámara rápida; para desenfocar una zona que se mueve hace falta DaVinci Resolve. Antes de entregar, la segunda persona revisa cuadro por cuadro con esta tabla como lista.

### 7.4 Conciliación con la guía ("se graba el ensayo, no la primera")

La guía (sección J) y el guion (`docs/plan-presentacion-final.md:132-136`) piden grabar una ejecución ya ensayada, porque la primera ejecución prevista era la rebanada vertical, que termina en rojo a propósito. El pedido nuevo es grabar la primera ejecución real. Las dos cosas se concilian así:

1. **Se graba siempre.** Grabar no gasta crédito; no grabar una ejecución que salió bien no tiene arreglo.
2. **La primera ejecución ya no es la rebanada:** es la cadena completa sin cómputo (fase 4), con qa y prod con sus valores, pensada para salir entera en verde. Como la cadena es secuencial, mientras dev no pase no se crea nada de qa ni de prod: el riesgo y el costo de depurar son los mismos que en la rebanada.
3. **Si sale en verde a la primera,** esa es la escena 3 y se puede decir en el video que es la primera ejecución real. La segunda ejecución (Cloud Run y balanceadores) entra como "un cambio aplicado por el pipeline".
4. **Si falla a medias,** se corrige y se relanza grabando otra vez. La escena 3 se arma con la **primera ejecución que termine completa en verde**, y la lámina de resultados dice cuántos intentos hubo y qué se corrigió (lámina 12, medido frente a diseñado). No se presenta un empalme como si fuera una sola corrida.
5. **Lo que no se hace:** destruir todo y volver a desplegar desde cero para tener una toma limpia. Costaría otras dos horas y otro medio día de crédito, la conexión de Private Service Access tarda cuatro días en liberarse (punto 87) y el nombre de una instancia de Cloud SQL borrada no se reutiliza de inmediato (punto 116). El costo no compensa.
6. **La escena 0 no tiene segunda toma.** Por eso el plan de `0-bootstrap` se ensaya sin grabar (fase 2.4) y los dos fallos previsibles (presupuesto y etiquetas) se resuelven antes con pilotos.

Costo de la opción recomendada frente a la de la guía (rebanada primero, despliegue completo después): ahorra una ejecución y unas dos horas; a cambio, qa y prod empiezan a costar la primera noche (unos 6 USD más por esa noche).
