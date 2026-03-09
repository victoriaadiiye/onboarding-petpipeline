CREATE TABLE IF NOT EXISTS pets (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);
