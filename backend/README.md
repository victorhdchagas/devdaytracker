# Backend

Este diretório contém o backend do projeto **mylife**.

## Estrutura

- `main.go`: Ponto de entrada da aplicação backend.
- `models/`: Modelos de dados.
- `handlers/`: Handlers para rotas e lógica de negócio.
- `services/`: Serviços de negócio, como rastreamento de atividades e detecção de jogos.
- `audio/`: Plugins e utilitários de áudio.
- `server/`: Inicialização e configuração do servidor.
- `assets/`: Arquivos estáticos utilizados pelo backend.
- `build/`: Arquivos de build e assets para servir.

## Banco de Dados

O backend utiliza um banco SQLite (`activities.db`) para armazenar dados de plugins e atividades.

## Como rodar

1. Instale as dependências:
   ```sh
   go mod tidy
   ```
2. Execute o backend:
   ```sh
   go run main.go
   ```

## Observações

- Certifique-se de que o arquivo `activities.db` existe ou será criado na primeira execução.
- Plugins podem ser configurados via banco de dados.
