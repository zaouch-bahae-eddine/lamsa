# Use Node.js image as the base
FROM node:20

# Set working directory in container
WORKDIR /usr/src/app

# Copy package.json and install dependencies
COPY package*.json ./
RUN npm install

# Copy the rest of the application code
COPY . .

# Expose the application port (assuming it's 3000)
EXPOSE 3000

# Start the application
CMD ["npm", "run", "dev"]
