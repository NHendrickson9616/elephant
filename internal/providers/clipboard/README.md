### Elephant Clipboard

Store clipboard history.

#### Features

- saves images and text history
- filter to show images only
- edit saved content
- localsend support
- pin items

#### Source URL exclusions

In `~/.config/elephant/clipboard.toml`, configure URL origins to exclude:

```toml
ignored_source_urls = [
    "chrome-extension://example-extension-id",
    "https://private.example"
]
```

The default is an empty list. Entries must be absolute URL origins (scheme and
host, optionally with a trailing slash), not patterns or path prefixes. All paths,
queries and fragments within a matching origin are excluded, for both text and
images. Scheme and host comparisons are case-insensitive; explicit ports must
match exactly. Unrelated hosts and subdomains do not match. Invalid configuration
origins are ignored. Restart Elephant after changing configuration.

The provider checks `chromium/x-source-url` before reading text or images. Missing,
empty or malformed source metadata does not exclude an entry. If this MIME type is
advertised but cannot be read, the event is skipped when exclusions are configured.
The existing `x-kde-passwordManagerHint` exclusion remains active independently.

Source URLs are advisory, not a security boundary. Applications can omit or forge
them, and different copying methods may supply different metadata. The existing
`wl-paste` architecture uses separate reads for notifications, MIME types, metadata
and payloads; these cannot be associated with the same clipboard offer. A selection
change between reads can therefore bypass exclusion or exclude an unrelated entry.
This feature reduces accidental retention; it does not guarantee that secrets
cannot enter history. Test each copying method with dummy data, including rapid
clipboard changes. Previously saved entries and image files are not removed.

#### Requirements

- `wl-clipboard`
- `imagemagick`
