

Vamos criar um chat bot app que se integrara com clientes como Telegran, whatsApp para responder mensages estilo um chatbot. 
Esta aplicacao, utilizara de LLMs do gemini para interpretar intençao do usuário, e através de sua base de conhecimento em um banco vetorial, irá responder o usuário. 
Neste primeiro MVP, iremos apenas responder mensagens de texto. 
Futuramente agregamos feature para responder audio e video 


# Decisoes tecnicas

Como linguagem de programacao, iremos utilizar typescript para o backend. 
Para nos ajudar a interarir com LLM e todo o flow, vamos utilizar a biblioteca langGraph do langChain. 

Como basde de dados, vamos usar um banco local chromaDB. 
Para modelo de embeding, vamos uar gemini-embedding-2.

Como estamos falando de um MVP, inicialmente o entrypoint devera ser via restEndpoint, onde o usuário ira utilizar de ferametnos como Postman, para chamar o endpoint /chat enviando uma mensagem "Liste os horarios de atendimento" e o app devera iniciar o flow dos agentes para iteragir com o usuário.

Para cada iteração do agent, armazenr o historico de mensagens do sytem e do client em memoria para ao final logar o timeline da conversa completa


Para que o chat tenha acesso ao chromaDB ele deverá invocar uma isntancia MCP em golang. 
Esta app em golang será a responsável por realizar o search no banco de dados, e por fornecer endpoint para persistencia de novos documentos `/ingest`



# Componentes 

chat (nodeJS) -> mcp (golang) -> chromaDB


# Casos de usos

UC01 - Usuário inicia a conversa no chat, solicitando horarios de atendimento 
O chat nao tem contexto sobre a informacao, aciona a tool `get_context` do mcp que realizar uma busca na base de dados `chromadb` buscando por horarios de atendimento. 
MCP encontra dados relevantes, e retorna ao chat que por sua vez informa ao usuário

UC02 - Usuário inicia a conversa no chat, solicitando horarios de atendimento 
O chat nao tem contexto, aciona a tool `get_context` do mcp, que ao realizar a consulta na base de dados, nao encotnra informacao relevante. 
Retorna dados vazioa so chat, que retorna uma mensagem default ao usuário: `Não tenho informações para sua consulta`



# Deploy 

Utilizar um dockerFile para build das imagens. 
para execucao local, criar um docker-compose.yaml, iniciando as duas apps e expondo o banco de dados ao mcp 