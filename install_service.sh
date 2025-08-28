#!/bin/bash

# Este script automatiza a criação e o gerenciamento de um SERVIÇO DE USUÁRIO systemd para o programa "MyLife".
# Ele assume que está sendo executado no diretório raiz do projeto e move os binários
# e arquivos de front-end para um diretório seguro em /opt.

# A execução deste script como um serviço de usuário resolve problemas de acesso
# a recursos gráficos (como xdotool e xprop) e variáveis de ambiente.

# --- Variáveis de Configuração ---
SERVICE_NAME="mylife"
GO_SOURCE="main.go"
BINARY_NAME="mylife-server"
# O arquivo de serviço agora é criado no diretório do usuário
SERVICE_FILE="${HOME}/.config/systemd/user/${SERVICE_NAME}.service"
USER_RUNNING_SCRIPT=$(whoami)
PROJECT_PATH=$(pwd)

# Novo caminho de instalação centralizado
INSTALL_PATH="/opt/${SERVICE_NAME}"
DB_FILE="${INSTALL_PATH}/activities.db"

# Caminhos específicos do projeto
BACKEND_PATH="${PROJECT_PATH}/backend"
FRONTEND_PATH="${PROJECT_PATH}/frontend"
ASSETS_PATH="${PROJECT_PATH}/assets"

# --- Funções de Ajuda ---
log_info() {
    echo ">>> INFO: $1"
}

log_error() {
    echo "!!! ERROR: $1" >&2
}

# --- Verificações Iniciais ---
if [ "$EUID" -eq 0 ]; then
    log_error "Por favor, não execute este script como root. Execute com './<nome_do_script>.sh'."
    exit 1
fi

log_info "Iniciando a instalação e atualização do serviço MyLife como um serviço de usuário..."
log_info "Caminho do projeto de origem: ${PROJECT_PATH}"
log_info "Caminho de instalação do serviço: ${INSTALL_PATH}"

# --- Passo 1: Criação do Diretório de Instalação ---
log_info "Garantindo que o diretório de instalação (${INSTALL_PATH}) exista..."
sudo mkdir -p "${INSTALL_PATH}"
if [ $? -ne 0 ]; then
    log_error "Falha ao criar o diretório de instalação. Verifique as permissões."
    exit 1
fi
sudo chown -R "${USER_RUNNING_SCRIPT}:${USER_RUNNING_SCRIPT}" "${INSTALL_PATH}"
log_info "Diretório de instalação criado com sucesso."

# --- Passo 2: Compilação do Backend (Go) e Mover para o diretório de instalação ---
log_info "Compilando o backend em Go..."
cd "${BACKEND_PATH}" || { log_error "Diretório 'backend' não encontrado."; exit 1; }
go build -o "${BINARY_NAME}" "${GO_SOURCE}"
if [ $? -ne 0 ]; then
    log_error "Falha na compilação do Go. Verifique o código e as dependências."
    cd "${PROJECT_PATH}"
    exit 1
fi
log_info "Compilação do Go concluída. Binário '${BINARY_NAME}' criado."

log_info "Movendo o binário para o diretório de instalação..."
sudo mv "${BACKEND_PATH}/${BINARY_NAME}" "${INSTALL_PATH}/"
if [ $? -ne 0 ]; then
    log_error "Falha ao mover o binário. Verifique as permissões."
    exit 1
fi
log_info "Binário '${BINARY_NAME}' movido para ${INSTALL_PATH}."
cd "${PROJECT_PATH}" || { log_error "Falha ao voltar para o diretório do projeto."; exit 1; }

# --- Passo 3: Construção do Frontend (NPM) e Mover para o diretório de instalação ---
if [ -d "$FRONTEND_PATH" ]; then
    log_info "Construindo o frontend com 'npm run build'..."
    cd "${FRONTEND_PATH}" || exit 1
    npm run build
    if [ $? -ne 0 ]; then
        log_error "Falha na construção do frontend. Verifique a pasta 'frontend' e as dependências do npm."
        cd "${PROJECT_PATH}"
        exit 1
    fi
    log_info "Construção do frontend concluída."
    
    # A pasta 'build' agora está em 'backend/build', vamos copiá-la
    cd "${PROJECT_PATH}" || { log_error "Falha ao voltar para o diretório do projeto."; exit 1; }
    log_info "Copiando o diretório de 'build' do frontend para o diretório de instalação..."
    sudo cp -R "${BACKEND_PATH}/build" "${INSTALL_PATH}/"
    log_info "Cópia da pasta 'build' concluída."
else
    log_info "Diretório do frontend não encontrado. Pulando a etapa de 'npm run build'."
fi

# --- Passo 4: Cópia da pasta 'assets' para o diretório de instalação ---
if [ -d "$ASSETS_PATH" ]; then
    log_info "Copiando a pasta 'assets' para o diretório de instalação..."
    sudo cp -R "${ASSETS_PATH}" "${INSTALL_PATH}/"
    log_info "Cópia da pasta 'assets' concluída."
else
    log_info "Diretório 'assets' não encontrado. Pulando a etapa de cópia."
fi

# --- Passo 5: Verificação de Permissões e Criação/Atualização do Arquivo de Serviço systemd ---
log_info "Ajustando permissões de arquivos..."
# Garante que o usuário que executa o script é o dono dos arquivos
sudo chown -R "${USER_RUNNING_SCRIPT}:${USER_RUNNING_SCRIPT}" "${INSTALL_PATH}"
# Garante que o binário e os arquivos têm permissões de execução e leitura
sudo chmod -R u+rwx,g+r,o+r "${INSTALL_PATH}"
log_info "Permissões de arquivos ajustadas."

log_info "Criando/Atualizando o diretório do serviço de usuário..."
mkdir -p "${HOME}/.config/systemd/user/"

log_info "Criando/Atualizando o arquivo de serviço systemd em ${SERVICE_FILE}..."
tee "${SERVICE_FILE}" > /dev/null <<EOF
[Unit]
Description=MyLife Activity Tracker Service
After=network.target
#Requires=graphical-session.target



[Service]
Type=simple
WorkingDirectory=/opt/mylife
ExecStartPre=/bin/sh -c 'timeout 30s /bin/sh -c "if systemctl --user is-active --quiet graphical-session.target; then until loginctl show-session $(loginctl list-sessions --no-legend | grep "seat0.*user" | awk "{print $1}" | head -n 1) -p State | grep -q "State=active"; do sleep 1; done; else exit 1; fi"'
ExecStart=/opt/mylife/mylife-server
Restart=always
RestartSec=5s
Environment="DISPLAY=:0"
TimeoutStopSec=5

[Install]
WantedBy=default.target
EOF

if [ $? -ne 0 ]; then
    log_error "Falha ao criar o arquivo de serviço systemd. Verifique as permissões."
    exit 1
fi

log_info "Arquivo de serviço systemd de usuário criado/atualizado com sucesso."

# --- Passo 6: Gerenciamento do Serviço systemd de Usuário ---
log_info "Recarregando o daemon do systemd de usuário..."
systemctl --user daemon-reload

log_info "Habilitando e reiniciando o serviço MyLife..."
systemctl --user enable "${SERVICE_NAME}.service"
systemctl --user restart "${SERVICE_NAME}.service"

log_info "Verificando o status do serviço..."
systemctl --user status "${SERVICE_NAME}.service"

log_info "Concluído! O serviço MyLife foi instalado e iniciado com sucesso."
log_info "Para verificar o status, use o comando: systemctl --user status mylife.service"
log_info "Para ver os logs, use o comando: journalctl --user -u mylife.service -f"
