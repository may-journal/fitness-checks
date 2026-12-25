# repeated-string-literals

Fails a string literal that appears three or more times across the repo's JS, TS and Swift sources.

## Behavior

[Requirement 0001](docs/requirements/0001-a-repeated-string-becomes-a-shared-constant.md)

## Example

```
fitness repeated-string-literals
```

```json
{
  "repeatedStringLiterals": {
    "allow": []
  }
}
```
