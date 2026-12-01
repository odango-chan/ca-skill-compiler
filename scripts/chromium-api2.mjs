// CA-SL 1.6.0 /2 Chromium Worker parity harness.
//
// It builds the api2 native CLI and the api2 WASM worker, runs the same
// BuildRequest through a real headless Chromium Web Worker and through the
// native Go binary, and compares the BuildResult plus every artifact byte.
//
// Run from the repository root: node scripts/chromium-api2.mjs

import { spawn, spawnSync, execFileSync } from 'node:child_process';
import { createServer } from 'node:http';
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from 'node:fs';
import path from 'node:path';

const repoRoot = process.cwd();
const webRoot = path.join(repoRoot, '.parity-api2');
const chromePath = process.env.CHROME_PATH || 'C:/Program Files/Google/Chrome/Application/chrome.exe';
const env = { ...process.env, GOWORK: 'off', CGO_ENABLED: '0' };

function fail(message) {
  console.error(`FAIL: ${message}`);
  process.exit(1);
}

function buildRequest() {
  // The nullable [T, "null"] field keeps the Native/Chromium byte comparison on
  // the three-state wrapper lowering, not just on the event-only path.
  const files = {
    'skills/demo/SKILL.md': '---\nname: demo\ndescription: demo\n---\n',
    'skills/demo/assurance/contract.yaml': 'when: "event.type == \'nsmf.create-sm-context\' && has(input.optionalField) && input.optionalField == null && has(input.optionalArray) && size(input.optionalArray) > 0"\nrequestSchema: schemas/req.schema.yaml\n',
    'skills/demo/assurance/procedure.yaml': 'start: n1\nnodes:\n  n1:\n    operation:\n      script: transform\n      arguments: {}\n      routes:\n        SUCCEEDED: SUCCEEDED\n',
    // nullable [T,"null"] keeps the three-state wrapper lowering in the parity
    // fixture; the optional array keeps the optional-array presence wrapper and
    // repeated-item mapping in it too.
    'skills/demo/schemas/req.schema.yaml': 'type: object\nadditionalProperties: false\nproperties:\n  optionalField:\n    type: [string, "null"]\n  optionalArray:\n    type: array\n    items:\n      type: string\n',
    // A referenced Script keeps the Script Registry artifact projection in the
    // Native/WASM byte comparison.
    'skills/demo/scripts/manifest.yaml': 'scripts:\n  transform:\n    file: scripts/transform.py\n    entrypoint: run\n    purpose: transform\n    inputSchema: schemas/transform-input.schema.yaml\n    outputSchema: schemas/transform-output.schema.yaml\n',
    'skills/demo/scripts/transform.py': 'def run(value=None):\n    return {}\n',
    'skills/demo/schemas/transform-input.schema.yaml': '{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}',
    'skills/demo/schemas/transform-output.schema.yaml': '{"type":"object","additionalProperties":false,"properties":{}}',
  };
  const encoded = Object.entries(files)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([file, content]) => ({ path: file, bytes: Buffer.from(content, 'utf8').toString('base64') }));
  return {
    apiVersion: 'connectionagent.io/compiler-build-request/2',
    languageTarget: 'connectionagent.io/v1.6.0',
    files: encoded,
    resolvedDependencies: [],
  };
}

function inspectionRequest() {
  // A valid Schema-only dependency makes DependencyInspection non-trivial, so
  // Native/WASM parity covers the public /2 inspection projection too.
  const manifest = {
    apiVersion: 'connectionagent.io/interface-package/2',
    packageId: 'urn:example:host',
    version: '2.0.0',
    languageTarget: 'connectionagent.io/v1.6.0',
    publisher: { id: 'urn:example:publisher', kind: 'host-context' },
    dependencies: [],
    exports: [{
      kind: 'schema', id: 'urn:example:context:subject:v1', owner: 'urn:example:owner',
      dialect: 'g4', path: 'subject.schema.json',
    }],
    files: [{ path: 'subject.schema.json' }],
  };
  const files = [
    { path: 'manifest.json', bytes: Buffer.from(JSON.stringify(manifest), 'utf8').toString('base64') },
    { path: 'subject.schema.json', bytes: Buffer.from('{}', 'utf8').toString('base64') },
  ];
  const encoded = [{ path: 'skills/demo/SKILL.md', bytes: Buffer.from('---\nname: demo\ndescription: demo\n---\n', 'utf8').toString('base64') }];
  return {
    apiVersion: 'connectionagent.io/compiler-build-request/2',
    languageTarget: 'connectionagent.io/v1.6.0',
    files: encoded,
    resolvedDependencies: [{
      dependencyId: 'host-context',
      kind: 'interface-package',
      stablePackageId: 'urn:example:host',
      version: '2.0.0',
      publisher: { id: 'urn:example:publisher', kind: 'host-context' },
      languageTarget: 'connectionagent.io/v1.6.0',
      interfacePackagePath: 'manifest.json',
      files,
    }],
  };
}

function externalOAS3Request(controllerWhen) {
  // An external OpenAPI 3.0 requestSchema root: the artifact records a pinned
  // dependency reference instead of a copied OAS3 document, so Native/WASM must
  // agree byte-for-byte on the descriptor, manifest and dependency closure too.
  // `controllerWhen=true` additionally reads the input, which makes the external
  // OAS 3.0 CEL input typing (07d) part of the byte comparison.
  const schemas = {
    SmContextCreateData: {
      type: 'object',
      required: ['supi'],
      properties: { supi: { type: 'string' }, ue: { $ref: '#/components/schemas/Ue' } },
    },
    Ue: { type: 'object', properties: { supi: { type: 'string' } } },
  };
  if (controllerWhen) {
    schemas.SmContextCreateData.properties.requestType = {
      type: 'string', enum: ['INITIAL_REQUEST', 'UPDATE_REQUEST'],
    };
    schemas.SmContextCreateData.properties.optionalNote = { type: 'string', nullable: true };
  }
  const source = JSON.stringify({
    openapi: '3.0.3',
    info: { title: 'SM Context', version: '1.0.0' },
    paths: {},
    components: { schemas },
  });
  const manifest = {
    apiVersion: 'connectionagent.io/interface-package/2',
    packageId: 'urn:example:3gpp:common',
    version: '1.0.0',
    languageTarget: 'connectionagent.io/v1.6.0',
    publisher: { id: 'urn:example:publisher:3gpp', kind: '3gpp-common' },
    dependencies: [],
    exports: [{
      kind: 'schema', id: 'urn:example:3gpp:SmContextCreateData',
      owner: 'urn:example:publisher:3gpp', dialect: 'openapi-3.0',
      path: 'TS29502.json', pointer: '#/components/schemas/SmContextCreateData',
    }, {
      kind: 'schema', id: 'urn:example:3gpp:Ue',
      owner: 'urn:example:publisher:3gpp', dialect: 'openapi-3.0',
      path: 'TS29502.json', pointer: '#/components/schemas/Ue',
    }],
    files: [{ path: 'TS29502.json' }],
  };
  const files = {
    'skills/demo/SKILL.md': '---\nname: demo\ndescription: demo\n---\n',
    'skills/demo/assurance/contract.yaml': 'dependencies:\n  tgpp-common: urn:example:3gpp:common\nrequestSchema: schemas/req.schema.yaml\nwhen: "' +
      (controllerWhen
        ? "event.type == 'nsmf.create-sm-context' && has(input.requestType) && input.requestType == 'INITIAL_REQUEST' && has(input.optionalNote) && input.optionalNote != null"
        : "event.type == 'nsmf.create-sm-context'") + '"\n',
    'skills/demo/assurance/procedure.yaml': 'start: n1\nnodes:\n  n1:\n    operation:\n      script: transform\n      arguments: {}\n      routes:\n        SUCCEEDED: SUCCEEDED\n',
    'skills/demo/scripts/manifest.yaml': 'scripts:\n  transform:\n    file: scripts/transform.py\n    entrypoint: run\n    purpose: transform\n    inputSchema: schemas/transform-input.schema.yaml\n    outputSchema: schemas/transform-output.schema.yaml\n',
    'skills/demo/scripts/transform.py': 'def run(value=None):\n    return {}\n',
    'skills/demo/schemas/transform-input.schema.yaml': '{"type":"object","additionalProperties":false,"properties":{"value":{"type":"number"}}}',
    'skills/demo/schemas/transform-output.schema.yaml': '{"type":"object","additionalProperties":false,"properties":{}}',
    'skills/demo/schemas/req.schema.yaml': '$ref: tgpp-common::urn:example:3gpp:SmContextCreateData\n',
  };
  const encoded = Object.entries(files)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([file, content]) => ({ path: file, bytes: Buffer.from(content, 'utf8').toString('base64') }));
  return {
    apiVersion: 'connectionagent.io/compiler-build-request/2',
    languageTarget: 'connectionagent.io/v1.6.0',
    files: encoded,
    resolvedDependencies: [{
      dependencyId: 'tgpp-common',
      kind: 'interface-package',
      stablePackageId: 'urn:example:3gpp:common',
      version: '1.0.0',
      publisher: { id: 'urn:example:publisher:3gpp', kind: '3gpp-common' },
      languageTarget: 'connectionagent.io/v1.6.0',
      interfacePackagePath: 'manifest.json',
      files: [
        { path: 'manifest.json', bytes: Buffer.from(JSON.stringify(manifest), 'utf8').toString('base64') },
        { path: 'TS29502.json', bytes: Buffer.from(source, 'utf8').toString('base64') },
      ],
    }],
  };
}

function prepareWorkspace() {
  rmSync(webRoot, { recursive: true, force: true });
  mkdirSync(webRoot, { recursive: true });
  const goRoot = execFileSync('go', ['env', 'GOROOT'], { encoding: 'utf8' }).trim();
  const wasmExec = [
    path.join(goRoot, 'lib', 'wasm', 'wasm_exec.js'),
    path.join(goRoot, 'misc', 'wasm', 'wasm_exec.js'),
  ].find((candidate) => existsSync(candidate));
  if (!wasmExec) fail('wasm_exec.js is not present in this Go installation');
  cpSync(wasmExec, path.join(webRoot, 'wasm_exec.js'));
  execFileSync('go', ['build', '-o', path.join(webRoot, 'skillc2.wasm'), './cmd/skillc2-wasm'], {
    cwd: repoRoot, env: { ...env, GOOS: 'js', GOARCH: 'wasm' }, stdio: 'inherit',
  });
  execFileSync('go', ['build', '-o', path.join(webRoot, 'skillc2-native.exe'), './cmd/skillc2'], {
    cwd: repoRoot, env, stdio: 'inherit',
  });
}

const workerSource = `
importScripts('wasm_exec.js');
self.onmessage = async (event) => {
  try {
    const go = new Go();
    const result = await WebAssembly.instantiateStreaming(fetch('skillc2.wasm'), go.importObject);
    go.run(result.instance);
    const deadline = Date.now() + 10000;
    while ((typeof self.skillc2Build !== 'function' || typeof self.skillc2Inspect !== 'function' || typeof self.skillc2Check !== 'function') && Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, 20));
    }
    const fn = event.data.command === 'inspect' ? self.skillc2Inspect
      : event.data.command === 'check' ? self.skillc2Check : self.skillc2Build;
    if (typeof fn !== 'function') {
      self.postMessage({ error: event.data.command + ' was not registered' });
      return;
    }
    self.postMessage({ raw: fn(JSON.stringify(event.data.request)) });
  } catch (error) {
    self.postMessage({ error: String(error) });
  }
};
`;

const pageSource = (requestJSON, command) => `<!doctype html>
<html><body><script>
const worker = new Worker('worker.js');
worker.onmessage = (event) => {
  document.title = 'DONE';
  const payload = event.data.error ? 'ERROR:' + event.data.error : 'RESULT:' + btoa(event.data.raw);
  document.body.textContent = payload;
};
worker.onerror = (event) => { document.body.textContent = 'ERROR:' + event.message; };
worker.postMessage({ request: ${JSON.stringify(requestJSON)}, command: ${JSON.stringify(command)} });
</script></body></html>`;

function startServer() {
  return new Promise((resolve) => {
    const server = createServer((request, response) => {
      const name = request.url === '/' ? '/index.html' : request.url;
      try {
        const data = readFileSync(path.join(webRoot, decodeURIComponent(name)));
        const type = name.endsWith('.wasm') ? 'application/wasm'
          : name.endsWith('.js') ? 'text/javascript' : 'text/html';
        response.writeHead(200, { 'Content-Type': type });
        response.end(data);
      } catch {
        response.writeHead(404);
        response.end('not found');
      }
    });
    server.listen(0, '127.0.0.1', () => resolve(server));
  });
}

function readArtifact(root) {
  const files = {};
  const walk = (directory, prefix) => {
    for (const entry of readdirSync(directory).sort()) {
      const full = path.join(directory, entry);
      const relative = prefix ? `${prefix}/${entry}` : entry;
      if (statSync(full).isDirectory()) walk(full, relative);
      else files[relative] = readFileSync(full);
    }
  };
  walk(root, '');
  return files;
}

async function runBrowser(request, command, label) {
  writeFileSync(path.join(webRoot, 'index.html'), pageSource(request, command));
  const server = await startServer();
  const port = server.address().port;
  const debugPort = 9400 + Math.floor(Math.random() * 400);
  const chrome = spawn(chromePath, [
    '--headless=new', '--disable-gpu', '--no-sandbox', '--disable-dev-shm-usage',
    `--remote-debugging-port=${debugPort}`,
    `--user-data-dir=${path.join(webRoot, 'chrome-profile-' + label)}`,
    `http://127.0.0.1:${port}/`,
  ], { stdio: 'ignore' });

  async function pageTarget() {
    for (let attempt = 0; attempt < 150; attempt++) {
      try {
        const list = await (await fetch(`http://127.0.0.1:${debugPort}/json/list`)).json();
        const page = list.find((target) => target.type === 'page' && target.webSocketDebuggerUrl);
        if (page) return page;
      } catch {
        // DevTools endpoint not ready yet.
      }
      await new Promise((resolve) => setTimeout(resolve, 200));
    }
    fail('chromium DevTools target did not become ready');
  }

  let body = '';
  try {
    const target = await pageTarget();
    const socket = new WebSocket(target.webSocketDebuggerUrl);
    await new Promise((resolve, reject) => {
      socket.onopen = resolve;
      socket.onerror = () => reject(new Error('DevTools websocket error'));
    });
    let nextId = 0;
    const pending = new Map();
    socket.onmessage = (event) => {
      const message = JSON.parse(event.data);
      if (message.id && pending.has(message.id)) {
        pending.get(message.id)(message);
        pending.delete(message.id);
      }
    };
    const send = (method, params) => {
      const id = ++nextId;
      return new Promise((resolve) => {
        pending.set(id, resolve);
        socket.send(JSON.stringify({ id, method, params }));
      });
    };
    const deadline = Date.now() + 90000;
    while (Date.now() < deadline) {
      const reply = await send('Runtime.evaluate', { expression: 'document.body.textContent', returnByValue: true });
      body = reply?.result?.result?.value || '';
      if (body.startsWith('RESULT:') || body.startsWith('ERROR:')) break;
      await new Promise((resolve) => setTimeout(resolve, 200));
    }
    socket.close();
  } finally {
    chrome.kill();
    server.close();
  }
  if (body.startsWith('ERROR:')) fail(`chromium ${label} worker error: ${body.slice(6)}`);
  if (!body.startsWith('RESULT:')) fail(`chromium ${label} produced no result: ${body.slice(0, 200)}`);
  return {
    payload: JSON.parse(Buffer.from(body.slice('RESULT:'.length), 'base64').toString('utf8')),
    transportBytes: body.length,
  };
}

// compareBuild runs one BuildRequest through the Native binary and through a
// real headless Chromium Worker, then compares the BuildResult and every
// artifact byte. It returns the observed file set for the summary.
async function compareBuild(nativeExe, request, label) {
  const requestPath = path.join(webRoot, `request-${label}.json`);
  writeFileSync(requestPath, JSON.stringify(request));
  const artifactDir = path.join(webRoot, `native-artifact-${label}`);
  const native = spawnSync(nativeExe, ['build', '--request', requestPath, '--out', artifactDir], { encoding: 'utf8' });
  if (native.status !== 0) fail(`${label}: native build failed: ${native.stdout}\n${native.stderr}`);
  const nativeResult = JSON.parse(native.stdout.trim().split('\n').pop());
  if (!nativeResult.success) fail(`${label}: native build result was not successful: ${JSON.stringify(nativeResult.diagnostics)}`);
  const nativeFiles = readArtifact(artifactDir);

  const buildRun = await runBrowser(request, 'build', `build-${label}`);
  const wasmPayload = buildRun.payload;
  const wasmResult = wasmPayload.result;
  if (!wasmResult.success) fail(`${label}: wasm build result was not successful: ${JSON.stringify(wasmResult.diagnostics)}`);
  if (!wasmPayload.files) {
    fail(`${label}: wasm build returned no artifact files: ${JSON.stringify(wasmPayload.result?.diagnostics || wasmPayload)}`);
  }
  const wasmFiles = {};
  for (const [name, value] of Object.entries(wasmPayload.files)) {
    wasmFiles[name] = Buffer.from(value, 'base64');
  }
  if (wasmResult.apiVersion !== nativeResult.apiVersion) fail(`${label}: BuildResult apiVersion differs`);
  const nativePaths = nativeResult.outputFiles.map((entry) => entry.path).sort();
  const wasmPaths = wasmResult.outputFiles.map((entry) => entry.path).sort();
  if (JSON.stringify(nativePaths) !== JSON.stringify(wasmPaths)) fail(`${label}: outputFiles differ between Native and Chromium Worker`);
  const paths = new Set([...Object.keys(nativeFiles), ...Object.keys(wasmFiles)]);
  for (const name of paths) {
    if (!nativeFiles[name]) fail(`${label}: native artifact missing ${name}`);
    if (!wasmFiles[name]) fail(`${label}: wasm artifact missing ${name}`);
    if (!nativeFiles[name].equals(wasmFiles[name])) fail(`${label}: artifact bytes differ: ${name}`);
  }
  return { paths, wasmResult, nativeResult, buildRun };
}

async function main() {
  const nativeExe = path.join(webRoot, 'skillc2-native.exe');
  prepareWorkspace();
  writeFileSync(path.join(webRoot, 'worker.js'), workerSource);

  const g4Run = await compareBuild(nativeExe, buildRequest(), 'g4');
  const oas3Run = await compareBuild(nativeExe, externalOAS3Request(false), 'oas3');
  const oas3WhenRun = await compareBuild(nativeExe, externalOAS3Request(true), 'oas3-when');
  const wasmResult = g4Run.wasmResult;
  const allPaths = g4Run.paths;
  const buildRun = g4Run.buildRun;

  const inspectRequest = inspectionRequest();
  const inspectRequestPath = path.join(webRoot, 'inspect-request.json');
  writeFileSync(inspectRequestPath, JSON.stringify(inspectRequest));
  const nativeInspect = spawnSync(nativeExe, ['inspect', '--request', inspectRequestPath], { encoding: 'utf8' });
  if (nativeInspect.status !== 0) fail(`native inspect failed: ${nativeInspect.stdout}\n${nativeInspect.stderr}`);
  const nativeInspection = JSON.parse(nativeInspect.stdout.trim().split('\n').pop());
  const inspectRun = await runBrowser(inspectRequest, 'inspect', 'inspect');
  const wasmInspection = inspectRun.payload;
  if (JSON.stringify(nativeInspection) !== JSON.stringify(wasmInspection)) {
    fail('DependencyInspection differs between Native and Chromium Worker');
  }
  if (!wasmInspection.dependencies || wasmInspection.dependencies.length !== 1 ||
      wasmInspection.dependencies[0].role !== 'schema-only' ||
      wasmInspection.dependencies[0].schemaExports.length !== 1) {
    fail(`unexpected inspection projection: ${JSON.stringify(wasmInspection)}`);
  }

  // `check` is snapshot-aware on both hosts: an external OAS 3.0 input-typed when
  // must type identically instead of failing closed only in the WASM build.
  const checkRequest = externalOAS3Request(true);
  const checkRequestPath = path.join(webRoot, 'check-request.json');
  writeFileSync(checkRequestPath, JSON.stringify(checkRequest));
  const nativeCheck = spawnSync(nativeExe, ['check', '--request', checkRequestPath], { encoding: 'utf8' });
  if (nativeCheck.status !== 0) fail(`native check failed: ${nativeCheck.stdout}\n${nativeCheck.stderr}`);
  const nativeCheckResult = JSON.parse(nativeCheck.stdout.trim().split('\n').pop());
  if (!nativeCheckResult.success) fail(`native check rejected the external OAS3 input when: ${JSON.stringify(nativeCheckResult.diagnostics)}`);
  const checkRun = await runBrowser(checkRequest, 'check', 'check');
  if (JSON.stringify(nativeCheckResult) !== JSON.stringify(checkRun.payload)) {
    fail(`check result differs between Native and Chromium Worker: ${JSON.stringify(nativeCheckResult)} vs ${JSON.stringify(checkRun.payload)}`);
  }

  console.log(JSON.stringify({
    status: 'PASS', typeUrl: wasmResult.apiVersion,
    files: [...allPaths].sort(), outputFiles: g4Run.wasmResult.outputFiles.length,
    transportBytes: buildRun.transportBytes,
    oas3Files: [...oas3Run.paths].sort(), oas3OutputFiles: oas3Run.wasmResult.outputFiles.length,
    oas3TransportBytes: oas3Run.buildRun.transportBytes,
    oas3WhenFiles: [...oas3WhenRun.paths].sort(), oas3WhenOutputFiles: oas3WhenRun.wasmResult.outputFiles.length,
    oas3WhenTransportBytes: oas3WhenRun.buildRun.transportBytes,
    checkSuccess: checkRun.payload.success,
    checkTransportBytes: checkRun.transportBytes,
    inspectDependencies: wasmInspection.dependencies.length,
    inspectTransportBytes: inspectRun.transportBytes,
  }));
}
main().catch((error) => fail(String(error)));