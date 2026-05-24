# Webscraper
CLI app written in Go that generates a JSON report of all "internal links" for any website on the internet.

## Setup
1. Clone the repo
```bash
git clone https://github.com/LunarDrift/webscraper
cd webscraper
```

2. Enter a website to scrape links from, including the max concurrency and max pages to search through
```bash
go run . "https:://example.com" 10 5
```

Once finished, the app will generate a `reports.json` file with all the scraped data
``` json
...
  {
    "url": "https://learnwebscraping.dev/practice/ecommerce/products/moonlit-tournament-blade-fan-1003/",
    "heading": "Moonlit Tournament Blade",
    "first_paragraph": "A polished blade that moves easily from the tournament lists to moonlit monster contracts.",
    "outgoing_links": [
      "https://learnwebscraping.dev/practice/ecommerce/",
      "https://learnwebscraping.dev/practice/ecommerce/",
      "https://learnwebscraping.dev/practice/ecommerce/categories/",
      "https://learnwebscraping.dev/practice/ecommerce/",
      "https://learnwebscraping.dev/practice/ecommerce/categories/",
      "https://learnwebscraping.dev/practice/ecommerce/categories/longswords/",
      "https://www.boot.dev"
    ],
    "image_urls": [
      "https://learnwebscraping.dev/images/catalog/longswords.svg"
    ]
  },
...
```
