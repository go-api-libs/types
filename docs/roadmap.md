# Roadmap

Work not yet done in this library.

- **More types.** The aim is a collection of the data types common in APIs, each
  validated and read from JSON the same way in all the libraries. There is
  `Email` so far.
- **Check the whole text of an email.** `Validate` accepts a text that has an
  email address in it, such as `write to a@example.com`, and refuses capital
  letters in the domain, such as `a@Example.com`. Being stricter can turn an
  answer the libraries read today into an error.
