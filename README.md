## Overview
A **primitive** text editing tool, designed for handling English text according to some rules related to spaces, articles and modifiers. Modifiers are a special word editing commands that follow one of this templates:
- `(<CMD_NAME>)`
- `(<CMD_NAME>, <WORDS_TO_EDIT>)` (spaces does not affect)

Unit of text for editing called a `lexeme`. This termin may help with understanding the code or the rules.

- All the properly handling examples with inputs and their correct outputs are in `assets/`
- The files in `assets/` also used for testing the program. Another, more "atomic" tests are in `internal/`

If parsing or file handling fails, you see print with an error message.


## Rules
There are properly handleable lexemes by groups (anothers will not follow the rules):
- *Word like lexemes* are words, articles and conjuctions.
    - Word is any unit that doesn't map with other groups of lexemes.
        For examples: "a[]", "#", "%", "-", ""
        Use ``` or `’` in contractions like "I'm", "You're" etc.
    - Conjuctions are `or` and `and`
- *Punctuations close to previous word* are `.`, `,`, `!`, `?`, `:`, `;`, `)`, `'` and `"`
- *Punctuations close to next word* are `(`, `'` and `"`
- *Modifiers* handles *Word like lexemes*

### Spaces
A lexeme have only 1 space before or/and after another one at most
Space will be passed between:
1. *Word like lexemes*
2. *Punctuation close to previous word* and *Word like lexemes*
3. *Punctuation close to previous word* and *Punctuation close to next word*

## Articles
Correcting are made for *Word like lexemes*. It will correct next *word like lexemes*, ignoring any other lexemes.

Correcting `a`:
- a apple -> an apples
- A apple -> An apples
- A APPLES -> AN APPLES
Correcting `an`:
- an carrot -> a carrot
- An carrot -> A carrot
- AN CARROT -> A CARROT
- aN CARROT -> a CARROT
- An CARROT -> A CARROT

Other examples is in `assets/inputs/articles.txt`.

## Modifiers
Available commands: hex, bin, up, low, cap. Registry does not affect.

You can see examples is in `assets/inputs/modifications.txt`.


## How to use
Go to the `cmd/go-reloaded`:
```sh
cd cmd/go-reloaded
```

Run with passing arguments in this way:
```sh
go run . <input_filepath> <output_filepath>
```


## Testing
Follow the commands being in root directory.

Basic tests:
```sh
go test ./internal/lexis
go test ./internal/semantics
go test ./internal/syntax
```

Much more use cases:
```sh
go test ./cmd/tests/
```