import type { Character, Episode } from "./types.js";

const API = `https://rickandmortyapi.com/api`;

const episodeId = 1;
const fetchAndCount = createFetchWithLogger(fetch);

async function badExample1() {
  const episode1: Episode = await fetchAndCount(
    `${API}/episode/${episodeId}`,
  ).then((res) => res.json());
  const charactersUrls = episode1.characters;
  console.log(
    `episode 1 has ${charactersUrls.length} characters (N=${charactersUrls.length})`,
  );

  const characters: Character[] = [];
  for (const url of charactersUrls) {
    const ch: Character = await fetchAndCount(url).then((res) => res.json());
    characters.push(ch);
  }
  console.log(`fetched all ${characters.length} characters`);
}

async function badExample2() {
  const episode1: Episode = await fetchAndCount(
    `${API}/episode/${episodeId}`,
  ).then((res) => res.json());
  const charactersUrls = episode1.characters;
  console.log(
    `episode 1 has ${charactersUrls.length} characters (N=${charactersUrls.length})`,
  );
  const charactersProms: Promise<Character>[] = charactersUrls.map((c) =>
    fetchAndCount(c).then((c) => c.json()),
  );
  const characters = await Promise.all(charactersProms);
  console.log(`fetched all ${characters.length} characters`);
}

async function goodExample() {
  const episode1: Episode = await fetchAndCount(
    `${API}/episode/${episodeId}`,
  ).then((res) => res.json());
  const charactersUrls = episode1.characters;
  console.log(
    `episode 1 has ${charactersUrls.length} characters (N=${charactersUrls.length})`,
  );
  const characterIds = charactersUrls.map((url) => url.split("/").at(-1));

  const characters = await fetchAndCount(
    `${API}/character/${characterIds.join(",")}`,
  ).then((res) => res.json());
  console.log(`fetched all ${characters.length} characters`);
}

try {
  await goodExample();
} catch (error) {
  console.log(error);
}

function createFetchWithLogger(fetchFn = fetch) {
  let count = 0;

  const wrappedFetch = async (...args: Parameters<typeof fetch>) => {
    count++;

    console.log(`Request #${count}:`, args[0]);

    const response = await fetchFn(...args);

    return response;
  };

  wrappedFetch.getRequestCount = () => count;

  return wrappedFetch;
}
