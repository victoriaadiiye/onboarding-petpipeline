-- Per-species tables
CREATE TABLE IF NOT EXISTS pets_cat (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);

CREATE TABLE IF NOT EXISTS pets_dog (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);

CREATE TABLE IF NOT EXISTS pets_hamster (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);

CREATE TABLE IF NOT EXISTS pets_rabbit (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);

CREATE TABLE IF NOT EXISTS pets_parrot (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);

CREATE TABLE IF NOT EXISTS pets_other (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);

-- Unified view across all species tables
CREATE TABLE IF NOT EXISTS pets_all AS pets_cat
ENGINE = Merge(currentDatabase(), '^pets_(cat|dog|hamster|rabbit|parrot|other)$');
