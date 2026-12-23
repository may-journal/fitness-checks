### 2026.12.23.2330

> Each WHEN of an acceptance can have its own Storybook page, named by its full ID such as `0001.1.2 Warning`.

- Feat: `swift-storybook-requirements` passes one page for each WHEN, counted from 1 through all of the acceptance's GIVENs.
- Feat: it fails a page for an unknown WHEN, a second page for one, and a WHEN left without a page.
- Feat: it fails an acceptance with both its own page and nested pages, naming both places.
- Docs: light and dark WHENs take a page each, under a label that names neither mode, since Storybook's header switches between them.
- Test: requirements 0002.1 and 0010.3 prove the pages and the count.
