import { execFileSync } from "node:child_process";
import { lstatSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { format, getFileInfo, resolveConfig } from "prettier";
import { readFile, writeFile } from "node:fs/promises";

process.chdir(fileURLToPath(new URL("../../", import.meta.url)));

function gitPaths(...args) {
    return execFileSync("git", args, { encoding: "utf8" })
        .split("\0")
        .filter(Boolean);
}

const write = process.argv.includes("--write");
const paths = new Set([
    ...gitPaths(
        "diff",
        "--name-only",
        "--diff-filter=ACMRT",
        "-z",
        "HEAD",
        "--",
    ),
    ...gitPaths("ls-files", "--others", "--exclude-standard", "-z"),
]);

for (const path of paths) {
    if (!lstatSync(path, { throwIfNoEntry: false })?.isFile()) continue;
    if ((await getFileInfo(path, { ignorePath: ".prettierignore" })).ignored)
        continue;
    let valid;
    if (path.endsWith(".go")) {
        valid = !execFileSync("gofmt", [write ? "-w" : "-l", "./" + path], {
            encoding: "utf8",
        });
    } else if (/^frontend\/.*\.(js|mjs|css|html|json)$/.test(path)) {
        const options = await resolveConfig(path, { editorconfig: true });
        const original = await readFile(path, "utf8");
        const formatted = await format(original, {
            ...options,
            filepath: path,
        });
        valid = formatted === original;
        if (write && !valid) {
            await writeFile(path, formatted);
            continue;
        }
    } else continue;
    if (!valid) {
        console.error(path);
        process.exitCode = 1;
    }
}
