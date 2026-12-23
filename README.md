# Advent of code

The goal of this repository to have all the Advent of Code challanges solved in Golang. The solutions should not be brute-force solutions, instead they should be algorithms and heuristics to solve the challange in less time.

# Result

[Here](https://taskat.github.io/aoc/branches/master/) you can see the latest results.

# Setup

## Git-crypt

The repo contains the inputs for all the solved puzzles, but Eric (author of Advent of Code) requested the inputs to not be publicly available. To solve this, git-crypt is used.

1. Install git-crypt:
    ```sudo apt install git-crypt```
2. Get the key file: ```echo "YOUR_BASE64_KEY" | base64 -d > /tmp/git-crypt.key```
3. Set up automatic decrypt-encrypt: ```git-crypt unlock /tmp/git-crypt.key```
4. Remove the key file (optional): ```rm /tmp/aoc-crypt.key```

After that, the inputs should be visible for you, but it sould be encrypted upon pushing to remote.
