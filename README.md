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
validates `marketplace.json` before they merge.
