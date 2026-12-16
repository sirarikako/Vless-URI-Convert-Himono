const { chromium } = require("playwright");
const assert = require("node:assert/strict");
const path = require("node:path");
const {pathToFileURL} = require("node:url");
const yaml = require("yaml");
const fixture = "vless://12345678-1234-4234-8234-123456789abc@example.invalid:443?encryption=none&security=tls&sni=tls.example.invalid&type=xhttp&host=host.example.invalid&path=%2Ftest&mode=auto&extra=%7B%22xPaddingBytes%22%3A%22100-1000%22%7D#Example";
(async () => {
  const browser = await chromium.launch({headless:true});
  try {
    for (const target of ["http://127.0.0.1:8765/", pathToFileURL(path.resolve("dist/offline.html")).href]) {
      const page = await browser.newPage({acceptDownloads:true});
      const requests = [];
      page.on("request", req => requests.push(req.url()));
      await page.goto(target);
      await page.locator("#convert:enabled").waitFor({timeout:30000});
      await page.locator("#input").fill(fixture);
      await page.locator("#convert").click();
      let data = yaml.parse(await page.locator("#output").inputValue());
      assert.equal(data.proxies[0].type, "vless");
      assert.equal(data.proxies[0].network, "xhttp");
      assert.equal(data.proxies[0].tls, true);
      assert.equal(data.proxies[0].servername, "tls.example.invalid");
      assert.equal(data.proxies[0]["xhttp-opts"].host, "host.example.invalid");
      assert.equal(data.proxies[0]["xhttp-opts"].path, "/test");
      assert.ok(data.proxies[0]["xhttp-opts"]["x-padding-bytes"]);
      assert.deepEqual(data.rules, ["MATCH,PROXY"]);
      assert.deepEqual(data["proxy-groups"][0].proxies, ["Example"]);
      for (const [preset, fallback] of [["gfw","DIRECT"],["cn","PROXY"],["detailed","其他流量"]]) {
        await page.locator("#routing").selectOption(preset);
        assert.equal(await page.locator("#output").inputValue(), "");
        assert.equal(await page.locator("#download").isDisabled(), true);
        await page.locator("#convert").click();
        data = yaml.parse(await page.locator("#output").inputValue());
        assert.equal(data.rules.at(-1), "MATCH," + fallback);
        assert.equal(data.proxies[0].network, "xhttp");
        const providers = data["rule-providers"];
        const groups = data["proxy-groups"];
        const targets = new Set(["DIRECT", ...groups.map(g=>g.name)]);
        const nodeNames = new Set(data.proxies.map(p=>p.name));
        for (const g of groups) for (const name of g.proxies) assert.ok(targets.has(name) || nodeNames.has(name));
        for (const rule of data.rules) {
          const parts = rule.split(",");
          if (parts[0] === "RULE-SET") {
            assert.ok(providers[parts[1]]);
            assert.ok(targets.has(parts[2]));
          }
        }
        for (const [id,p] of Object.entries(providers)) {
          const kind = id.startsWith("geoip-") ? "geoip" : "geosite";
          assert.equal(p.format, "mrs");
          assert.equal(p.behavior, kind === "geoip" ? "ipcidr" : "domain");
          assert.equal(p.interval, 86400);
          assert.equal(p.proxy, "PROXY");
          assert.equal(p.url, "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/meta/geo/" + kind + "/" + id.slice(kind.length+1) + ".mrs");
        }
        if (preset === "gfw") assert.ok(data.rules.includes("RULE-SET,geosite-gfw,PROXY"));
        if (preset === "cn") {
          assert.ok(data.rules.includes("RULE-SET,geosite-cn,DIRECT"));
          assert.ok(data.rules.includes("RULE-SET,geoip-cn,DIRECT"));
        }
        if (preset === "detailed") {
          assert.equal(groups.find(g=>g.name==="Apple").proxies[0],"DIRECT");
          assert.equal(groups.find(g=>g.name==="人工智能").proxies[0],"PROXY");
          assert.ok(data.rules.indexOf("RULE-SET,geosite-youtube,YouTube") < data.rules.indexOf("RULE-SET,geosite-google,Google"));
          await page.locator("#input").fill(fixture.replace("#Example","#PROXY")+"\n"+fixture.replace("#Example","#Apple")+"\n"+fixture.replace("#Example","#GLOBAL"));
          await page.locator("#convert").click();
          const collision = yaml.parse(await page.locator("#output").inputValue());
          assert.deepEqual(collision.proxies.map(p=>p.name),["PROXY-2","Apple-2","GLOBAL-2"]);
          await page.locator("#input").fill(fixture);
        }
      }
      await page.locator("#routing").selectOption("global");
      await page.locator("#convert").click();
      data = yaml.parse(await page.locator("#output").inputValue());
      assert.deepEqual(data.rules, ["MATCH,PROXY"]);
      assert.equal(data["rule-providers"], undefined);
      const download = page.waitForEvent("download");
      await page.locator("#download").click();
      assert.equal((await download).suggestedFilename(), "config.yaml");
      await page.locator("#mode").selectOption("provider");
      assert.equal(await page.locator("#routing-panel").isVisible(), false);
      await page.locator("#input").fill(Buffer.from(fixture+"\n"+fixture).toString("base64"));
      await page.locator("#convert").click();
      data = yaml.parse(await page.locator("#output").inputValue());
      assert.equal(data.proxies.length, 2);
      assert.notEqual(data.proxies[0].name, data.proxies[1].name);
      assert.deepEqual(Object.keys(data), ["proxies"]);
      await page.locator("#mode").selectOption("nodes");
      await page.locator("#convert").click();
      assert.equal(yaml.parse(await page.locator("#output").inputValue()).proxies.length, 2);
      await page.locator("#mode").selectOption("template");
      await page.locator("#input").fill(fixture);
      await page.locator("#template").fill("proxies:\n  - {name: Example, type: direct}\nrules: ['MATCH,DIRECT']\nproxy-groups: []");
      await page.locator("#convert").click();
      data = yaml.parse(await page.locator("#output").inputValue());
      assert.equal(data.proxies.length, 2);
      assert.notEqual(data.proxies[0].name, data.proxies[1].name);
      assert.deepEqual(data.rules, ["MATCH,DIRECT"]);
      await page.locator("#input").fill("invalid");
      await page.locator("#convert").click();
      assert.equal(await page.locator("#output").inputValue(), "");
      assert.equal(await page.locator("#download").isDisabled(), true);
      await page.locator("#clear").click();
      assert.equal(await page.locator("#input").inputValue(), "");
      assert.equal(await page.locator("#template").inputValue(), "");
      assert.ok(requests.every(url => target.startsWith("file:") ? url.startsWith("file:") || url.startsWith("blob:") : url.startsWith("http://127.0.0.1:8765/") || url.startsWith("blob:")));
      console.log(target.startsWith('file:') ? 'Offline HTML tests passed' : 'Online site tests passed');
      await page.close();
    }
    console.log("Chromium online and offline smoke tests passed");
  } finally { await browser.close(); }
})().catch(err => {console.error(err.message); process.exitCode=1;});
