# Google Places Data Fetcher + Parser

- Get data from Places API and parse it (as of now)

> Will be adding more functionalities as they come about; keep subscribed here



> The logic for fetch/parse/display+save is **mostly** complete. However, this program is written for lay(wo)men; implication: requires an easy-to-use frontend. Thinking of using [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea)


## Usage

### Usage with Cities

- Download the Latest Release from [Releases](https://github.com/vrittech/GoogleMapsInfo/releases)
- Execute as follows:

```bash
.\GoogleMapsScraperLatest.exe -search "Marketing Agencies in" -number 20 -cities .\cities.txt
```



### Default

You can find the `.exe` file in the Releases section [here](https://github.com/vrittech/GoogleMapsInfo/releases/tag/v2.1.0)

Download the `.exe` file and double click it to run. 

**IMPORTANT**: Requires a GCP API Key to run.


## Contributing/Local Setup

- Clone the repo: `git clone https://github.com/suyash-vrit/GoogleMapsInfo.git`
- Install `Go` from [here](https://go.dev/doc/install)
- `cd GoogleMapsInfo && go run .`

### Available Flags for non-interactive usage
- `-search`: Provide the search term
- `-number`: Cap the number of results returned
- `cities`: Provide a file path *(can be relative or absolute)* containing new-line separated list of cities for granular, accurate, and maximal results
  - e.g. 
	If `cities.txt` in the same directory contains:
```bash
New York City, New York

Baltimore, Maryland

Herndon, Virginia

Boston, Massachusetts
```

Then, I can run the script as:

	`.\GoogleMapsScraperLatest.exe -search "Schools in" -number 20 -cities .\cities.txt`

And this will fetch 20 schools in nyc, 20 schools in baltimore, 20 in boston, and quit.


## Footnotes
> The latest binary *(potentially unstable)* will be at `bin/GoogleMapsFetcher.exe`

> Stable Binaries will be in the **Releases** section

> [05/12/2025 16:40] Thinking of adding a html frontend for interacting w/ the tool (hmm..)
