<a name="readme-top"></a>


<div align="center">

[![Stargazers][stars-shield]][stars-url] [![Issues][issues-shield]][issues-url] [![MIT License][license-shield]][license-url]

</div>


<!-- PROJECT LOGO -->
<br />
<div align="center">
  <a href="https://github.com/riceandbea/distortion">
    <img src="./assets/static/icon.png" alt="Logo" width="80" height="80">
  </a>

<h3 align="center">Distortion</h3>

  <p align="center">
    App for image manipulation
    <br />
    <br />
    <a href="https://riceandbea.github.io/distortion/">View Website</a>
    ·
    <a href="https://github.com/riceandbea/distortion/issues/new?labels=bug&template=bug-report---.md">Report Bug</a>
    ·
    <a href="https://github.com/riceandbea/distortion/issues/new?labels=enhancement&template=feature-request---.md">Request Feature</a>
  </p>
</div>



<!-- TABLE OF CONTENTS -->
<details>
  <summary>Table of Contents</summary>
  <ol>
    <li>
      <a href="#about-the-project">About The Project</a>
    </li>
    <li><a href="#usage">Usage</a></li>
    <li><a href="#contributing">Contributing</a></li>
    <li><a href="#license">License</a></li>
  </ol>
</details>



<!-- ABOUT THE PROJECT -->
## About The Project

Distortion is a web-based tool designed for manipulating images. It offers a user-friendly interface to apply various transformations to images.

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- Usage -->
## Usage

### Running locally

The app processes images entirely in your browser. Build the WebAssembly module
and serve the static files from a local HTTP server (opening `index.html` as a
`file://` URL is not supported):

```bash
mkdir -p dist
cp assets/static/index.html assets/static/main.js assets/static/icon.png dist/
GOOS=js GOARCH=wasm go build -o dist/main.wasm ./cmd/wasm
goroot="$(go env GOROOT)"
if [ -f "$goroot/lib/wasm/wasm_exec.js" ]; then
  cp "$goroot/lib/wasm/wasm_exec.js" dist/wasm_exec.js
else
  cp "$goroot/misc/wasm/wasm_exec.js" dist/wasm_exec.js
fi
python3 -m http.server 8000 --directory dist
```

Then open <http://localhost:8000>. Processing is local; image bytes are not
uploaded.

## Contributing

Contributions are what make the open source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

If you have a suggestion that would make this better, please fork the repo and create a pull request. You can also simply open an issue with the tag "enhancement".
Don't forget to give the project a star! Thanks again!

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- LICENSE -->
## License

Distributed under the GNU Affero General Public License v3.0. See `LICENSE` for more information.

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- MARKDOWN LINKS & IMAGES -->
<!-- https://www.markdownguide.org/basic-syntax/#reference-style-links -->
[stars-shield]: https://img.shields.io/github/stars/riceandbea/distortion.svg?style=for-the-badge
[stars-url]: https://github.com/riceandbea/distortion/stargazers
[issues-shield]: https://img.shields.io/github/issues/riceandbea/distortion.svg?style=for-the-badge
[issues-url]: https://github.com/riceandbea/distortion/issues
[license-shield]: https://img.shields.io/github/license/riceandbea/distortion.svg?style=for-the-badge
[license-url]: https://github.com/riceandbea/distortion/blob/master/LICENSE
