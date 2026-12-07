#!/bin/bash
# ========================================
# Script de Despliegue Kaja POS SaaS
# Despliega la aplicación en el VPS usando Docker + Traefik
# ========================================

set -e

# Colores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuración
VPS_IP="xprad.com"
VPS_USER="root"
VPS_PASSWORD="STfewFnS73LQM2" # Contraseña actual (rotar después)
PROJECT_DIR="/opt/kaja"
LOCAL_PROJECT="./"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Despliegue Kaja POS SaaS${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# Verificar que los archivos locales existen
if [ ! -f "./compose/docker-compose.yml" ]; then
    echo -e "${RED}Error: No se encontró docker-compose.yml en el directorio actual${NC}"
    exit 1
fi

# Función para ejecutar comandos SSH con contraseña
run_ssh() {
    sshpass -p "$VPS_PASSWORD" ssh -o StrictHostKeyChecking=false "$VPS_USER@$VPS_IP" "$1"
}

run_scp() {
    # Usar scp con contraseña via STDIN o variable de entorno
    # Aquí usamos el método de heredoc con sshpass
    sshpass -p "$VPS_PASSWORD" scp -r -o StrictHostKeyChecking=false "$2" "$VPS_USER@$VPS_IP:$1"
}

# Paso 1: Crear directorio en VPS
echo -e "${YELLOW}Paso 1: Creando directorio en VPS...${NC}"
run_ssh "mkdir -p $PROJECT_DIR"

# Paso 2: Subir archivos del proyecto
echo -e "${YELLOW}Paso 2: Subiendo archivos del proyecto...${NC}"
run_scp "$PROJECT_DIR" "./compose"

# Paso 3: Configurar variables de entorno en VPS
echo -e "${YELLOW}Paso 3: Configurando variables de entorno en VPS...${NC}"
run_ssh <<EOF
# Crear directorio de .env
mkdir -p $PROJECT_DIR/compose

# Configurar contraseña de base de datos
cat > $PROJECT_DIR/compose/.env <<'ENVEOF'
POSTGRES_PASSWORD=STfewFnS73LQM2
DOMAIN_NAME=kaja.xprad.com
LETSENTRYPT_EMAIL=admin@kaja.xprad.com
ENVEOF

# Hacer .env invisible y solo accesible por root
chmod 600 $PROJECT_DIR/compose/.env

# Asegurar que Docker y Docker Compose estén instalados
if ! command -v docker &> /dev/null; then
    echo "Docker no instalado. Instalando..."
    curl -fsSL https://get.docker.com -o get-docker.sh
    sh get-docker.sh
fi

if ! command -v docker-compose &> /dev/null; then
    echo "Docker Compose no instalado. Instalando..."
    curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
    chmod +x /usr/local/bin/docker-compose
fi

# Crear red Docker si no existe
docker network create kaja-net 2>/dev/null || true

# Levantar los contenedores
cd $PROJECT_DIR
docker-compose -f docker-compose.yml up -d

# Esperar a que la base de datos esté lista
echo "Esperando a que la base de datos esté lista..."
for i in \$(seq 1 30); do
    if docker exec kaja-db pg_isready -U kaja_user -d kaja_db 2>/dev/null; then
        echo "Base de datos lista!"
        break
    fi
    echo "Intento \${i}/30: Base de datos no lista, esperando..."
    sleep 2
done

# Generar claves SSL autofirmadas para Traefik (si no existen)
if [ ! -f /etc/traefik/certs/kaja.xprad.com.pem ]; then
    mkdir -p /etc/traefik/certs
    openssl req -x509 -newkey rsa:4096 -keyout /etc/traefik/certs/kaja.xprad.com.key -out /etc/traefik/certs/kaja.xprad.com.pem -days 365 -nodes -subj "/CN=kaja.xprad.com"
fi

echo "Configuración básica completada!"
EOF

# Paso 4: Verificar estado
echo -e "${YELLOW}Paso 4: Verificando estado de los servicios...${NC}"
sleep 5

echo -e "${GREEN}Verificando contenedores running...${NC}"
run_ssh "docker ps --format '{{.Names}}: {{.Status}}'"

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Despliegue completado exitosamente${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "🌐 Accede a tu aplicación en: https://kaja.xprad.com"
echo -e "📚 Documentación API: https://kaja.xprad.com/swagger/index.html"
echo -e "🔧 Panel Admin: https://kaja.xprad.com/admin"
echo -e "🗄️ Adminer (gestión BD): https://adminer.kaja.xprad.com"
echo ""
echo -e "${YELLOW}⚠️ PRÓXIMOS PASOS:${NC}"
echo "1. Rotar la contraseña de la base de datos en el VPS"
echo "2. Configurar DNS real para kaja.xprad.com apuntando a la IP del VPS"
echo "3. Solicitar certificado SSL real mediante Let's Encrypt"
echo "4. Probar el flujo P2P offline con dispositivos KMP"
echo "5. Configurar el primerDueño y tenant en la aplicación"