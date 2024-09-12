# Use Node.js image as the base
FROM node:20

# Set working directory in container
WORKDIR /usr/src/app

# Copy package.json and install dependencies
COPY package*.json ./
RUN npm install

# Copy the rest of the application code
COPY . .

EXPOSE 3001

# Start the application
CMD ["npm", "run", "dev"]
