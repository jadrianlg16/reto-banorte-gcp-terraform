#!/bin/bash
# Guion de arranque de las VM del MIG (metadato startup-script). compute.tf lo genera con
# templatefile: el puerto y la ruta son los de la verificación de salud del MIG
# (var.mig_http_port y var.mig_health_check_path). El agente de invitado de GCE lo corre como
# root en CADA arranque, así que es idempotente: reescribe los archivos solo si cambian,
# reinicia el servicio solo si cambió algo e instala dnsutils solo si falta dig.
#
# 1. Servicio systemd bnt-mig-health: responde 200 en la ruta de la verificación de salud (404 en
#    lo demás) con el python3 de la imagen, sin instalar paquetes. Sin él la imagen base (copia
#    de Debian 12) no sirve HTTP y la autocuración del MIG recrearía la VM sin fin.
# 2. dnsutils (dig) para las pruebas de DNS hacia on-premises, por el Cloud NAT del spoke. Sin
#    salida a internet sigue sin fallar: getent hosts no lo necesita.
#
# Su salida queda en el diario: sudo journalctl -u google-startup-scripts.service
# Plantilla de Terraform: los $ de bash van sin llaves (las llaves son de templatefile).

set -u

readonly HTTP_PORT='${http_port}'
readonly HEALTH_PATH='${replace(health_check_path, "'", "'\\''")}'
readonly UNIT_NAME='bnt-mig-health.service'
readonly SERVER_FILE='/usr/local/lib/bnt-mig-health/server.py'
readonly UNIT_FILE="/etc/systemd/system/$UNIT_NAME"

log() {
  echo "bnt-mig-startup: $*"
}

# Escribe la entrada estándar en $1 con el modo $2 solo si el contenido cambió.
# Devuelve 0 si escribió y 1 si el archivo ya estaba igual.
write_if_changed() {
  local dest="$1" mode="$2" tmp
  tmp="$(mktemp)"
  cat >"$tmp"
  if [ -f "$dest" ] && cmp -s "$tmp" "$dest"; then
    rm -f "$tmp"
    return 1
  fi
  install -D -m "$mode" "$tmp" "$dest"
  rm -f "$tmp"
  return 0
}

# apt-get con límites de tiempo: espera el candado de dpkg (unattended-upgrades corre al
# arrancar) y nunca deja colgado el arranque si no hay salida a internet.
apt_install() {
  export DEBIAN_FRONTEND=noninteractive
  timeout 300 apt-get -q -o DPkg::Lock::Timeout=120 update || log "aviso: apt-get update falló"
  timeout 600 apt-get -q -o DPkg::Lock::Timeout=120 install -y --no-install-recommends "$@"
}

# GET a la ruta de salud por 127.0.0.1 con /dev/tcp de bash (sin curl). 0 si responde 200.
# Corre en una subshell: un exec que no conecta no puede terminar el guion, y el 2>/dev/null
# (antes del /dev/tcp, para que calle el "Connection refused") solo vale dentro de ella.
health_ok() (
  exec 2>/dev/null 3<>"/dev/tcp/127.0.0.1/$HTTP_PORT" || exit 1
  printf 'GET %s HTTP/1.0\r\nHost: localhost\r\n\r\n' "$HEALTH_PATH" >&3
  status_line=""
  IFS= read -r -t 5 status_line <&3
  case "$status_line" in
    "HTTP/1."?" 200 "*) exit 0 ;;
  esac
  exit 1
)

# --- 1. Servicio de la verificación de salud -----------------------------------------------

if ! command -v python3 >/dev/null 2>&1; then
  # No debería pasar: las imágenes Debian de GCE traen unattended-upgrades, que depende de python3.
  log "no hay python3 en la imagen; se intenta instalar por el Cloud NAT"
  apt_install python3 || log "ERROR: sin python3 no hay verificación de salud y el MIG recreará la VM"
fi
PYTHON_BIN="$(command -v python3 || echo /usr/bin/python3)"

changed=0

write_if_changed "$SERVER_FILE" 0644 <<'PY' && changed=1
"""Health check server of the MIG VM. Written by the startup-script on every boot: do not edit."""
import http.server

PORT = ${http_port}
HEALTH_PATH = ${jsonencode(health_check_path)}


class Handler(http.server.BaseHTTPRequestHandler):
    server_version = "bnt-mig-health"
    sys_version = ""

    def _reply(self, send_body):
        if self.path.split("?", 1)[0] == HEALTH_PATH:
            code, body = 200, b"ok\n"
        else:
            code, body = 404, b"not found\n"
        self.send_response(code)
        self.send_header("Content-Type", "text/plain; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if send_body:
            self.wfile.write(body)

    def do_GET(self):
        self._reply(True)

    def do_HEAD(self):
        self._reply(False)

    def log_message(self, format, *args):
        # No log line per probe: health checks arrive every few seconds.
        pass


http.server.ThreadingHTTPServer(("0.0.0.0", PORT), Handler).serve_forever()
PY

write_if_changed "$UNIT_FILE" 0644 <<UNIT && changed=1
[Unit]
Description=Health check HTTP server of the MIG VM (port $HTTP_PORT)
Wants=network-online.target
After=network-online.target
StartLimitIntervalSec=0

[Service]
ExecStart=$PYTHON_BIN $SERVER_FILE
Restart=always
RestartSec=2
Environment=PYTHONDONTWRITEBYTECODE=1
DynamicUser=yes
AmbientCapabilities=CAP_NET_BIND_SERVICE
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes

[Install]
WantedBy=multi-user.target
UNIT

if [ "$changed" -eq 1 ]; then
  log "servicio $UNIT_NAME escrito o actualizado; se reinicia"
  systemctl daemon-reload
  systemctl enable "$UNIT_NAME"
  systemctl restart "$UNIT_NAME"
else
  log "servicio $UNIT_NAME sin cambios"
  systemctl enable "$UNIT_NAME"
  systemctl start "$UNIT_NAME"
fi

healthy=0
for _ in $(seq 1 15); do
  if health_ok; then
    healthy=1
    break
  fi
  sleep 2
done
if [ "$healthy" -eq 1 ]; then
  log "la verificación de salud responde 200 en el puerto $HTTP_PORT"
else
  log "ERROR: la verificación de salud no responde 200 en el puerto $HTTP_PORT (systemctl status $UNIT_NAME)"
fi

# --- 2. dnsutils (dig) ---------------------------------------------------------------------

if command -v dig >/dev/null 2>&1; then
  log "dig ya está instalado"
elif apt_install dnsutils; then
  log "dnsutils instalado"
else
  log "aviso: no se pudo instalar dnsutils (¿sin salida por el Cloud NAT?); getent hosts sigue disponible"
fi

exit 0
