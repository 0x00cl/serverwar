# Server War Web

This directory contains the assets and docs for the documentation of the API.

It uses redoc-cli to generate the documentation, this generate an swagger.json file that is used by the API to serve the documentation and an index.html that serves the documentation.

## Requirements

You'll need to have Node.js with npm and npx installed.

## How to generate the documentation

Where the Makefile is do `make swagger-html`.

## How to serve the documentation

You can check the generated documentation by simply running a webserver in this directory, for example:

```bash
python3 -m http.server 8081
```

Then open http://localhost:8081/docs in your browser.