# no-contrastive-reframing

Flags the "not X, it's Y" reframing and other writing tics of generated text in markdown prose and code comments. A reframing rejects a claim and then restates the real point. An example is `It's not a workout. It's a lifestyle.` It favors precision over recall, so it fires narrowly and leaves ordinary negations alone.

## Behavior

[Requirements](docs/requirements)

## Rules

Each tic names its rule in the failure.

| Rule | Fails on |
| --- | --- |
| `postpositive-fragment` | `The work, ready before you asked.` |
| `negation-run` | `No setup. No config. Just run it.` |
| `self-answered-question` | `The result? A faster build.` |
| `here-reveal` | `Here's the thing: the cache is cold.` |
| `stock-phrase` | `We delve into a rich tapestry of logs.` |

## Example

```
fitness no-contrastive-reframing
```

It reads no `.fitnessrc.json` key.
