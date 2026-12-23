# strato_cloud_test

## Design architecture notes and tradeoffs

- **SQLite for the database:** this is a simple database project, and SQLite runs locally with no server to set up. Something like MongoDB or an AWS database would be overkill.
- **A Python script to populate the data:** the example values don't have to be typed into the terminal each time. New users are added by editing the `users` array in `populate_db.py`.
- **Date calculations in Go:** the days since password change and days since last access are calculated by the API, not the frontend. The frontend displays the values Go returns, and only handles the date picker, the MFA filter and row highlighting.
- **One JSON object per user:** the frontend loops through the objects and uses each one to fill a table row, which is intuitive.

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


## Add new users

Add this line in this format to the `users` array in `populate_db.py`:

```python
("Username", "2026-12-01", "2026-12-01", None, "2026-12-20", None, True),
```

The order is: user, create date, password change date, days since change, last access date, days since access, MFA.

Then run from the project root:

```bash
python3 populate_db.py
```
