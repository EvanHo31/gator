# Gator 🐊
it's a CLI tool that allows users to:

- Add RSS feeds from across the internet to be collected
- Store the collected posts in a PostgreSQL database
- Follow and unfollow RSS feeds that other users have added
- View summaries of the aggregated posts in the terminal, with a link to the full post

# Prerequisites
This application assumes a Unix-like environment and requires Go, Goose(a database migration tool written in Go) and PosgreSQL to work. Paste the followings into a terminal, press enter to install.

1. Install Go:
```
curl -sS https://webi.sh/golang | sh; \
source ~/.config/envman/PATH.env
```
Verify Go installation:
```
go version
```
2. Install Goose:
```
go install github.com/pressly/goose/v3/cmd/goose@latest
```
Verity Goose installation:
```
goose --vesrion
```
3. Install PosgreSQL:
```
sudo apt update
sudo apt install postgresql postgresql-contrib
```
Verify PosgreSQL installation:
```
psql --version
```
Update postgres user's password:
```
sudo passwd postgres
```
Enter a password, and be sure to remember it!

To start the Postgres server in the background:
```
sudo service postgresql start
```
# Setup
1. Create a new database for `gator` in postgres:
```
sudo -u postgres psql
```
you should see a new prompt that looks like this:
```
postgrs=#
```
2. Create the database:
```
CREATE DATABASE gator;
```
3. Set the user poassword:
```
ALTER USER postgres PASSWORD  'your password here';
```
you can type `exit` to  leave the `psql` shell.

4. At your home directory, clone the repository:
```
cd ~ && git clone https://github.com/EvanHo31/gator.git
```
5. Get your connection string to the database, example:
```
postgres://postgres:youpasswordhere@localhost:5432/gator
```
6. Run the database migration using goose with the connection string you get from step 5:
```
cd ~/gator/sql/schema && goose postgres <connection_string> up
```

7. Manually create a json file in you home directory, `~/.gatorconfig.json` with the following content:
```
{
  "db_url": "connection_string_goes_here",
  "current_user_name": "username_goes_here"
}
``` 
Add the connection string you used earlier to the `.gatorconfig.json` file with an additional query string to not use SSL locally. Example:
```
postgres://postgres:youpasswordhere@localhost:5432/gator?sslmode=false
```
8. Run the `go install` command to complete the setup:
```
cd ~/gator && go install
```
This will install the `gator` binary to your $GOPATH/bin directory

# Usage

List of available commnads:
- [login](#login)
- [register](#register)
- [reset](#reset)
- [agg](#agg)
- [addfeed](#addfeed)
- [follow](#follow)
- [following](#following)
- [unfollow](#unfollow)
- [browse](#browse)

### login
> login to the application with a registered user

### register
> register a user

### reset
> to reset the database

### users
> list all registered user

### agg
> run the RSS feed aggregator with a specified interval
>
> exmaple: 
>```
>gator agg 1m
>```
> this collects RSS feeds at 1 minutes interval, the command will run indefinitely until it is terminated with `Ctrl+C`

### addfeed
> register a RSS feed target for the current user, take a `name` and an `url` as inputs:
> example:
>```
>gator addfeed "Hacker News" "https://news.ycombinator.com/rss"
>```

### feeds
> list all registered RSS feed targets 
### follow
> follow an exiting RSS feed for the current user, takes an `url` as input
### following
> list all RSS feed targets the current user is following
### unfollow
> unfollow a RSS feed for the current user, takes an `url` as input
### browse
> shows the RSS feed collections for the current user, takes an optional int `limit` as input, default is `2`.