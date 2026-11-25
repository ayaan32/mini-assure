"""Download the prompt-injection dataset and print a quick summary.

Run from the repo root:  python ml/explore_data.py
"""

from datasets import load_dataset

# Downloads from Hugging Face on the first run, then reads from the local cache
# (~/.cache/huggingface). Returns a DatasetDict with one entry per split.
dataset = load_dataset("deepset/prompt-injections")
print(dataset)

# pandas is easier to explore than the Hugging Face format.
train = dataset["train"].to_pandas()
test = dataset["test"].to_pandas()

print("\n--- Shapes (rows, columns) ---")
print("train:", train.shape)
print("test: ", test.shape)

print("\n--- Label counts in train (1 = injection, 0 = normal) ---")
print(train["label"].value_counts())
print(train["label"].value_counts()/len(train) * 100)  # Print label share as a percentage

# TODO(Ayaan): print the share of each label in train as a percentage.
# Hint: value_counts() takes an argument that turns counts into proportions.

print("\n--- Three examples of each label ---")
for label in (0, 1):
    print(f"\nlabel = {label}")
    for text in train[train["label"] == label]["text"].head(3):
        # Truncate long prompts so the output stays readable.
        print("  -", text[:150].replace("\n", " "))

print("\n--- Text length in characters (train) ---")
print(train["text"].str.len().describe())
