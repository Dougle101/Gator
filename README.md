# Gator Readme
Gator is a CLI based RSS feed aggregator.

---


## Prerequisites
This program will require you to have installed both Postgres and Go, and use Go to install Goose.

**Postgres**

Official downloads: https://www.postgresql.org/download/
Common setup commands (depending on platform):

    macOS (Homebrew): brew install postgresql@15 && brew services start postgresql@15

    Debian / Ubuntu: sudo apt install postgresql postgresql-contrib && sudo systemctl start postgresql

    Arch Linux: sudo pacman -S postgresql

    Database creation: createdb gator (or via psql -U postgres -c "CREATE DATABASE gator;")

**Go**

Official site/Download: https://go.dev/dl/

Installation guide: https://go.dev/doc/install

**Goose**

Installation command (after installing Go):
```
go install github.com/pressly/goose/v3/cmd/goose@latest
```

---

## Creating the Database
In order to use this program you need to set up a database using Postgres.

### First, start the service (or check it is already running):

Once started, Postgres automatically listens on localhost:5432.
To check if the service is running (I recommend doing this after starting the service manually, too):
```
psql -U postgres
```
(On Linux, default authentication often expects running psql under the system's postgres user: sudo -u postgres psql).

---

To start the service (depending on platform):

Linux (Ubuntu / Debian / systemd):
```
sudo systemctl start postgresql
# To make it start automatically on boot:
sudo systemctl enable postgresql
```
macOS (via Homebrew):
```
brew services start postgresql
```
Windows:
```
Postgres usually installs as a Windows Service that starts automatically.
If stopped, start it via the Services app (services.msc) by finding postgresql-x64-... and clicking Start.
```
## Second, create the database:
After running psql -U postgres your terminal should be interfacing with the Postgres service as the user 'postgres' (this is Postgres' default admin created when installing, Linux defaults to no password, Windows had you set the password, macOS (via Homebrew) creates a user/password identical to your macOS user/password).

Now all you have to do is run a command to create the database (gator is the default used by this program):
```
create database <database_name>
```
I recommend creating a new user for interacting with the database, but the default config will assume using the user 'postgres' with the password 'Postgres'.

```sql
-- Run this command inside the Postgres terminal to set the password
ALTER USER postgres WITH PASSWORD 'Postgres';
```
```sql
-- Alternatively create a new user. This will require you to change the config file as detailed below.
CREATE USER gatoruser WITH PASSWORD 'strongpassword';
GRANT ALL PRIVILEGES ON DATABASE gator TO gatoruser;
```
After doing this you can exit psql's terminal environment, the other commands are run from your default terminal environment.

## Third, install the program:
More details are given below, but for now you just need the install command and your database url:
```
go install https://github.com/Dougle101/Gator
```
```
postgres://[user]:[password]@[host (localhost is you)]:[port (default 5432)]/[database_name]?sslmode=disable

default:
postgres://postgres:Postgres@localhost:5432/gator?sslmode=disable
```
## Fourth, set up the database:
Now that the database has been created, you will need to create the tables - That's what you installed Goose for. Navigate to the program directory (./gator) then run the command below (replace <db_url> with your databse url):
```
goose -dir sql/schema postgres "<db_url>" up
```

---

## Installation and Configuration
Installation is another simple go install command:
```
go install https://github.com/Dougle101/Gator
```
The config file will be generated on first run in $HOME/.gatorconfig.json using the following defaults:
```
db_url: postgres://postgres:Postgres@localhost:5432/gator?sslmode=disable
current_user: None
```
**IMPORTANT: DO NOT MOVE OR RENAME THE GENERATED FILE, IT IS HARDCODED TO READ FROM THIS LOCATION.**

You should change the db_url to whatever you have set up using Postgres, the format is as follows:
```
postgres://[user]:[password]@[host (localhost is you)]:[port (default 5432)]/[database_name]?sslmode=disable
```

---

## Commands
The following is a list of commands and a brief description for each:
```
gator login <username>: Sets the config's current user to the specified username, user must exist in the database.
gator register <username>: Sets the config's current user to the specified username and creates an entry for the user in the database.
gator users: Lists all users in the database
gator agg <interval>: Starts aggregating all feeds in the database, one feed per interval. Intervals should be written as 1m0s (or similar).
gator addfeed <name> <url>: Adds a feed to the database under the given name from the given URL. Automatically follows for the current user.
gator feeds: Lists all feeds in the database.
gator follow <url>: Follows a feed with a given URL.
gator following: Lists all feeds the current user has followed.
gator unfollow <url>: Unfollows a feed with a given URL.
gator browse <Optional: amount>: Lists all posts from the user's followed feeds that have been collected by 'agg', up to the given amount, newest first. Defaults to 3.
```
