#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = ["playwright"]
# ///
"""Finds texts that don't fit in other languages, although the English ones do.

    uv run scripts/layout.py http://127.0.0.1:46221 [LANGUAGE...] [--pages /,/u/1001,/settings]

It opens the pages in Chrome, on a computer and on a phone, and lists texts that stick out of their box or
get cut off, and short ones such as buttons that need another line. Look at those on the page: another line
is often fine. Pages that need a login aren't checked.
"""

import argparse
import asyncio
import collections
import re

from playwright.async_api import Browser, async_playwright

PAGES = "/,/u/1001,/leaderboard,/clans,/b/315,/login,/register?stopsign=1,/premium,/team,/doc,/doc/faq,/patcher,/friends"
WIDTHS = (1200, 390)
PAGES_AT_ONCE = 6
SHORT = 40

# Returns the place of each text on the page, how many lines it has, and how far it sticks out of its box.
# Parts of a sentence count as one line, as they can break anywhere.
TEXTS = r"""() => {
  const place = (e) => {
    const steps = [];
    for (; e && e !== document.body; e = e.parentElement) {
      const name = typeof e.className === "string" ? e.className.trim().split(/\s+/).slice(0, 2).join(".") : "";
      steps.unshift(e.tagName.toLowerCase() + (name && "." + name) + ":" + [...e.parentElement.children].indexOf(e));
    }
    return steps.join(" > ");
  };
  const found = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const text = walker.currentNode.data.trim().replace(/\s+/g, " ");
    const parent = walker.currentNode.parentElement;
    if (!text || parent.closest("script, style, noscript, time, #language-selector")) continue;
    const range = document.createRange();
    range.selectNodeContents(walker.currentNode);
    let block = parent;
    while (getComputedStyle(block).display.startsWith("inline") && block !== document.body) block = block.parentElement;
    const alone = block.textContent.trim().replace(/\s+/g, " ") === text;
    const lines = new Set([...range.getClientRects()].filter((r) => r.width).map((r) => Math.round(r.top))).size;
    if (!lines || getComputedStyle(parent).visibility === "hidden") continue;
    const right = range.getBoundingClientRect().right;
    let tooWide = 0;
    for (let box = parent, i = 0; box && box !== document.body && i < 8; box = box.parentElement, i++) {
      const { display } = getComputedStyle(box);
      const rect = box.getBoundingClientRect();
      if (rect.width && display !== "inline" && display !== "contents")
        tooWide = Math.max(tooWide, Math.round(right - rect.right));
    }
    found.push([place(parent), text, alone ? lines : 1, tooWide]);
  }
  return found;
}"""


async def texts(browser: Browser, site: str, language: str, pages: list[str]) -> dict[tuple, list]:
    found = {}
    slots = asyncio.Semaphore(PAGES_AT_ONCE)

    async def visit(width: int, page: str) -> None:
        async with slots:
            context = await browser.new_context(viewport={"width": width, "height": 900})
            await context.add_cookies([{"name": "language", "value": language, "url": site}])
            tab = await context.new_page()
            await tab.goto(site + page, wait_until="load")
            await tab.wait_for_timeout(1500)
            await tab.evaluate("document.fonts.ready")
            for place, text, lines, too_wide in await tab.evaluate(TEXTS):
                found[width, page, place] = [text, lines, too_wide]
            await context.close()

    await asyncio.gather(*[visit(width, page) for width in WIDTHS for page in pages])
    return found


async def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("site")
    parser.add_argument("languages", nargs="*")
    parser.add_argument("--pages", default=PAGES)
    options = parser.parse_args()
    site, pages = options.site.rstrip("/"), options.pages.split(",")

    async with async_playwright() as playwright:
        browser = await playwright.chromium.launch(channel="chrome")
        tab = await browser.new_page()
        await tab.goto(site + "/doc")
        codes = await tab.eval_on_selector_all("[data-lang]", "all => all.map((e) => e.dataset.lang)")
        english = await texts(browser, site, "en", pages)
        for language in options.languages or [code for code in codes if code != "en"]:
            problems = collections.defaultdict(list)
            for key, (text, lines, too_wide) in (await texts(browser, site, language, pages)).items():
                _, english_lines, english_too_wide = english.get(key, ["", 0, 0])
                if not english_lines:
                    continue
                width, page, place = key
                if too_wide > max(2, english_too_wide):
                    problem = f"{too_wide}px too wide"
                elif lines > english_lines and len(text) <= SHORT:
                    problem = f"{lines} lines instead of {english_lines}"
                else:
                    continue
                spot = re.sub(r":\d+", "", " > ".join(place.split(" > ")[-2:]))
                problems[width, spot, problem].append(f"{page} {text!r}")
            print(f"{language}: {len(problems)} to look at")
            for (width, spot, problem), where in problems.items():
                more = f" and {len(where) - 1} more" if len(where) > 1 else ""
                print(f"  {width}px, {spot}: {problem}: {where[0]}{more}")
        await browser.close()


asyncio.run(main())
