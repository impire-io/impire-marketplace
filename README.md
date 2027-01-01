# impire-marketplace

The Impire marketplace: a git repository of solutions, read by the solutions
service of an Impire install.

It is the default marketplace source of every Impire install. An install
offers it to every workspace without anyone adding it, reads it without a
token, and re-reads it hourly. An install that must not reach the internet
switches it off in its install document (`default_marketplace`).

It is empty for now: `marketplace.json` at the root lists no solution. A
solution is listed there by a name and the path of its manifest in this
repository, the manifest naming every image by reference and digest.

Anyone can read this repository; changes come by pull request, and the check
validates `marketplace.json` before they merge (the job `marketplace` of
`.github/workflows/check.yml`).

Every manifest `marketplace.json` lists passes the manifest check of the
library, `impire-sdk-go`, at the version `go.mod` pins (the job `manifests`,
`cmd/manifests`): a pull request listing one the check refuses fails, naming
the field. A manifest is written in grammar `1`; one with no `grammar` is
refused for it. The check is advisory: what only the platform decides, such as
the names it keeps for itself, what a key may hold and how a view is processed,
it does not look at. The solutions service checks every manifest again when it
reads the repository, and decides. `make manifests` runs the check here;
`make fmt && make test && make lint` is the gate before every commit.
