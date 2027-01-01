import readline from "node:readline";
import * as cheerio from "cheerio";
import { Window } from "happy-dom";

const rl = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });

function parseHTML(html, baseURL) {
  const $ = cheerio.load(html);
  const resolve = (value) => {
    try { return new URL(value, baseURL).href; } catch { return ""; }
  };
  const images = [];
  $("img").each((_, el) => {
    const src = $(el).attr("src") || $(el).attr("data-src");
    if (src) images.push(resolve(src));
  });
  return {
    title: $("title").first().text().trim(),
    description: $('meta[name="description"], meta[property="og:description"]').first().attr("content") || "",
    images: [...new Set(images.filter(Boolean))]
  };
}

// happy-dom is used only as a DOM implementation. Remote scripts are never
// loaded or evaluated automatically.
function inspectDOM(html, baseURL) {
  const window = new Window({ url: baseURL });
  window.document.write(html);
  const result = {
    title: window.document.title,
    imageCount: window.document.images.length
  };
  window.happyDOM.abort();
  return result;
}

for await (const line of rl) {
  let id;
  try {
    const request = JSON.parse(line);
    id = request.id;
    if (request.op === "parse-html") {
      process.stdout.write(JSON.stringify({ id, ok: true, result: parseHTML(request.html || "", request.url) }) + "\n");
    } else if (request.op === "inspect-dom") {
      process.stdout.write(JSON.stringify({ id, ok: true, result: inspectDOM(request.html || "", request.url) }) + "\n");
    } else {
      process.stdout.write(JSON.stringify({ id, ok: false, error: "operação desconhecida" }) + "\n");
    }
  } catch (error) {
    process.stdout.write(JSON.stringify({ id, ok: false, error: String(error?.message || error) }) + "\n");
  }
}
