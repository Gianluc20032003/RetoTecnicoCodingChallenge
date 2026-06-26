FROM node:18-alpine

WORKDIR /usr/src/app

# Copiamos package.json
COPY package.json ./

# Instalamos dependencias
RUN npm install

# Copiamos el resto del código
COPY . .

# Exponemos el puerto de Express
EXPOSE 3000

# Comando para ejecutar la aplicación
CMD ["npm", "start"]
