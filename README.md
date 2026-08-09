# ws

# / shell func to create a dirs and files at a same time /
# mkdfile() { mkdir -p -- "$1" && touch -- "$1"/"$2" }
# sample cmd -> mkdfile dir1/dir2 file1 file2 file3

# User Onboarding #

- /register API .. This API should only be used one time for a account.
- /login API .. This API is used for user login after user been logged out.
- /auth API .. This API is used to get a Authentication token; can be OAUTH or JWT.
