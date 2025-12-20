#!/usr/bin/env python3
import sys
import json
import traceback
import cloudscraper
import os
from pathlib import Path


def scrape_url(scraper, url, output_path=None):
    """Scrape a URL and optionally save to a file."""
    try:
        resp = scraper.get(url, timeout=10)
        out = {
            "status_code": resp.status_code,
            "html": resp.text,
            "cookies": resp.cookies.get_dict(),
            "headers": dict(resp.headers),
        }

        # Write to file if output path is specified
        if output_path:
            # Create directory if it doesn't exist
            Path(output_path).parent.mkdir(parents=True, exist_ok=True)
            with open(output_path, 'w', encoding='utf-8') as f:
                json.dump(out, f, ensure_ascii=False, indent=2)
            print(json.dumps({"success": True, "url": url, "output": output_path}))
        else:
            print(json.dumps(out, ensure_ascii=False))

        return True
    except Exception as e:
        out = {
            "error": str(e),
            "traceback": traceback.format_exc(),
            "url": url
        }
        print(json.dumps(out, ensure_ascii=False))
        return False


def process_from_file(scraper, file_path):
    """Process URLs from a JSON file."""
    with open(file_path, 'r', encoding='utf-8') as f:
        data = json.load(f)

    total = 0
    success = 0

    for retailer_code, sources in data.items():
        for source in sources:
            url = source.get("url")
            path = source.get("path")
            if url and path:
                total += 1
                print(f"Scraping {retailer_code}: {url}", file=sys.stderr)
                if scrape_url(scraper, url, path):
                    success += 1
                sys.stdout.flush()

    print(json.dumps({"total": total, "success": success, "failed": total - success}))


def process_from_stdin(scraper):
    """Process URLs from stdin (one JSON per line)."""
    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
            url = req["url"]
            output_path = req.get("output")
            scrape_url(scraper, url, output_path)
        except Exception as e:
            out = {
                "error": str(e),
                "traceback": traceback.format_exc()
            }
            print(json.dumps(out, ensure_ascii=False))
        sys.stdout.flush()


def main():
    scraper = cloudscraper.create_scraper()

    # Check if a file path is provided as argument
    if len(sys.argv) > 1:
        file_path = sys.argv[1]
        process_from_file(scraper, file_path)
    else:
        # Fall back to stdin mode
        process_from_stdin(scraper)


if __name__ == "__main__":
    main()
