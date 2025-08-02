# mylife — Visão Geral do Projeto

O projeto **mylife** é uma aplicação composta por backend (Go) e frontend (React + TypeScript) voltada para rastreamento, análise e notificação de atividades do usuário em tempo real no desktop.

## Objetivo

O objetivo principal do **mylife** é monitorar atividades do usuário, detectar contextos (como uso de aplicativos ou jogos), registrar eventos e permitir a execução de plugins para automação, notificações e integração com outros sistemas. O sistema é extensível via plugins, que podem ser configurados e gerenciados dinamicamente.

## Componentes

- **Backend (Go):**
  - Gerencia plugins, atividades e integrações.
  - Armazena dados em um banco SQLite.
  - Expõe APIs para o frontend e manipula lógica de negócio.
- **Frontend (React + TypeScript):**
  - Interface web para visualização, configuração e acompanhamento das atividades e plugins.
  - Comunicação com o backend via API.

## Funcionalidades-chave

- Rastreamento de atividades do usuário.
- Execução e configuração dinâmica de plugins (áudio, notificações, etc).
- Interface web para gerenciamento.
- Armazenamento local dos dados.

---

Este arquivo serve para fornecer contexto rápido e objetivo para LLMs ou revisores sobre o propósito e arquitetura do projeto.
