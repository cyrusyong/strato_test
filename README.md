# strato_cloud_test

## Setup frontend

Update nvm and reload it:

```bash
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.42.0/install.sh | bash
```

```bash
source "$HOME/.nvm/nvm.sh"
```

Install the latest LTS version of Node.js and update npm:

```bash
nvm install --lts
```

```bash
nvm install-latest-npm
```

Install the packages and start the dev server:

```bash
cd frontend
```

```bash
npm install
```

```bash
npm run dev
```

Open the link provided after running `npm run dev` to access the frontend

## Setup Go API

Install Go

```bash
brew install go
```

Check the install:

```bash
go version
```


Start the API from the project root. The first run downloads its dependencies.

```bash
cd api
```

```bash
go run .
```

Open <http://localhost:8080/api/users>
