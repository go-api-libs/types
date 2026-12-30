- **Checked as it is read**: an answer with an invalid email address is an error, not a surprise later on.
- **Valid means valid by the standard**: `Email` accepts an address mail can be sent to, as [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321#section-4.1.2)
  defines it, and nothing around it, such as a name or white space.
- **An empty string is no email**, and is left empty.
- **The same type in every library**, so that a value from one fits another.
