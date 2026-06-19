FROM node:20-alpine

WORKDIR /app

# Copy dependency configs
COPY package.json ./

# Install packages
RUN npm install

# Copy source code
COPY . .

# Expose Vite default port
EXPOSE 5173

# Run Vite dev server with host binding
CMD ["npm", "run", "dev"]
