# GCP Landing Zone with Terraform

A Google Cloud data center defined entirely as code: a hub-and-spoke network, three environments, disaster recovery in a second region, and a GitHub Actions pipeline that deploys all of it without a single stored key.

**An empty project becomes three running environments in 53 minutes**, counted from the first command. We built it, deployed it to real Google Cloud projects, ran a failover drill, measured the results, and tore it down.

Capstone by a team of four at Tecnológico de Monterrey (TC3003B, networks and distributed services), with **Banorte** as the industry partner. December 2026.

*[Versión en español](README.es.md), with the course labs and deliverables. The technical documentation is in Spanish.*

![Architecture overview: GitHub Actions deploys through OIDC into one Google Cloud project holding the shared base, a hub VPC connected to an on-premises site over IPsec and BGP, and separate dev, qa and prod environments, each with its own load balancer, compute, database and VPC](gcp-datacenter/docs/diagramas/img/01-vista-general.png)

## Measured results

Measured on real Google Cloud projects on December 2 and 3, 2026.

| Goal | Result |
|---|---|
| Build the platform from zero in under 90 minutes | **53 min 23 s** in a new, empty project; 1 h 05 min including the domains and HTTPS certificates |
| Recover production in another region within 4 hours | **18 min 1 s** until the app answered over HTTPS from `us-east4`; estimated data loss of 0 s |
| Nothing in production created by hand | **0 unmanaged resources** out of 1,646 inventoried, after a short, documented allowlist |
| A second plan changes nothing | **No changes** in all 8 pipeline-managed roots |
| The pipeline catches a policy violation | A test pull request failed 3 policy checks and never merged |
| Reach on-premises over a private network | 8 of 8 VPN tunnels up and private DNS resolving, against a simulated site |
| No critical or high CIS findings | **0 open** in a Prowler CIS 3.0 scan; accepted deviations are muted and documented one by one |

The evidence for each row, with commands and run numbers, is in the [deployment report](gcp-datacenter/docs/despliegue-prueba-gratuita.md#41-objetivos-medibles-y-criterios-de-aceptación) and the [CIS scan](gcp-datacenter/docs/escaneo-cis-prowler.md).

## How a change reaches production

```mermaid
flowchart LR
  PR["Pull request"] --> C["Static checks<br/>fmt, validate, TFLint,<br/>Checkov, terraform test"]
  C --> P["Plan<br/>read-only account"]
  P --> O["Conftest<br/>12 policy rules"]
  O --> M["Merge to main"]
  M --> B["Base"] --> H["Hub network"] --> D["dev"] --> S{"Smoke test"}
  S -->|pass| Q["qa"] --> R["prod"]
  S -->|fail| X["Stop"]
```

- **No stored keys.** GitHub gets short-lived credentials through Workload Identity Federation. Nine service accounts split the work, so the account that deploys dev is not the one that deploys prod.
- **What was reviewed is what runs.** The plan is fingerprinted with SHA-256, and the apply stops if the fingerprint no longer matches.
- **Drift is checked on a schedule.** A daily workflow plans every root again and compares Cloud Asset Inventory with the Terraform state to find anything created outside it.
- **Teardown is a workflow too.** It destroys dev or qa, then searches for orphaned resources.

## What is inside

| Area | What it covers |
|---|---|
| **Network** | Hub and three isolated spokes over VPC peering, HA VPN with BGP, Cloud NAT, private DNS, deny-by-default firewall policies |
| **Workloads** | Cloud Run, GKE and managed instance groups, each switched on per environment, behind a global HTTPS load balancer with Cloud Armor |
| **Data** | Cloud SQL on private IP only, regional high availability in prod, a cross-region replica, customer-managed encryption keys |
| **Security** | Separate service accounts per environment, Secret Manager, Binary Authorization, audit alerts, a control-by-control CIS v5.0 map |
| **Operations** | Dashboards and alerts, budget, off-hours shutdown for dev and qa, five runbooks, a cost estimate |

By the numbers: **24 modules** of our own, each with a README, an example and tests; **524** `terraform test` run blocks; **12** Conftest rules checked against **43** sample plans; and **29** architecture decision records.

## Decisions worth reading

The decision records are in Spanish.

- [One project instead of many](gcp-datacenter/docs/adr/0029-un-solo-proyecto.md): the partner asked for a single project, so we redesigned a multi-project landing zone and wrote down which isolation was lost.
- [State and failover that survive losing the primary region](gcp-datacenter/docs/adr/0022-estado-y-conmutacion-sin-depender-de-la-region-primaria.md): a recovery plan is useless if it needs the region that is down.
- [Hardening the pipeline's identity](gcp-datacenter/docs/adr/0023-endurecimiento-de-la-identidad-del-pipeline.md): which workflow, branch and environment can obtain each account.
- [Accepted CIS deviations](gcp-datacenter/docs/adr/0027-desviaciones-aceptadas-del-cis.md): what does not comply, why, and what would fix it.

## Explore the code

```text
gcp-datacenter/
  modules/      24 reusable modules
  stages/       0-bootstrap → 1-base → 2-networks → 3-workloads
  policies/     Conftest rules, their tests and sample plans
  scripts/      local checks and pipeline helpers
  tests/        Terratest and end-to-end tests
  docs/         decisions, runbooks, diagrams, costs, CIS map
.github/workflows/   pr, apply, drift, destroy, terratest
labs/, entregas/     course labs and deliverables
```

Start with the [technical README](gcp-datacenter/README.md) or the [network](gcp-datacenter/docs/diagramas/img/02-red.png), [data](gcp-datacenter/docs/diagramas/img/03-aplicacion-y-datos.png), [security](gcp-datacenter/docs/diagramas/img/04-seguridad-y-operacion.png) and [pipeline](gcp-datacenter/docs/diagramas/img/05-pipeline.png) diagrams.

## Try it without a cloud account

With Conftest installed, the policy suite runs offline:

```bash
git clone https://github.com/jadrianlg16/reto-banorte-gcp-terraform.git
cd reto-banorte-gcp-terraform/gcp-datacenter
bash scripts/policy-check.sh
```

`bash scripts/check.sh` runs the full static suite. It also needs Terraform 1.11 or later, TFLint and Checkov, and downloads the Google provider.

To deploy it to your own project, follow the [step-by-step guide](gcp-datacenter/docs/guia-colaborador-gcp.md). It costs money: at list prices from November 2026, the minimal three-environment setup was [estimated](gcp-datacenter/docs/estimacion-de-costos.md) at about USD 20 to 22 per day, and the full design at USD 80 to 117.

## Limits

- **Nothing is running now.** Both Google Cloud projects were shut down on December 3, 2026.
- **It ran on a free trial with no organization.** Organization policies and VPC Service Controls exist as optional code and were never applied.
- **GKE was created in both regions but ran no workload.** Memorystore, Filestore, Backup and DR and the internal load balancer were tested only without Google Cloud.
- **The on-premises site was simulated** with a separate VPC, and the 99.9% availability target was never measured.
- **Eight medium CIS findings on GKE** were still open in the last scan.

This is academic work, not a Banorte production system.
