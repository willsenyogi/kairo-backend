
import os
import sys
from pathlib import Path
from datetime import datetime, timezone

import psycopg2

from dotenv import load_dotenv
from psycopg2.extras import execute_values


BASE_DIR = Path(__file__).resolve().parent.parent

load_dotenv(BASE_DIR / ".env")


DB_CONFIG = {
    "host": os.getenv("DB_HOST", "localhost"),
    "port": os.getenv("DB_PORT", "5432"),
    "dbname": os.getenv("DB_NAME"),
    "user": os.getenv("DB_USER"),
    "password": os.getenv("DB_PASS"),
}


CATEGORIES = [
    "Apparel",
    "Art & Stationery",
    "Automotive",
    "Baby & Kids",
    "Bags & Accessories",
    "Beauty & Wellness",
    "Books & Media",
    "Collectibles",
    "Crafts & DIY",
    "Digital Goods",
    "Food & Drink",
    "Furniture",
    "Garden & Plants",
    "Health & Personal Care",
    "Home & Living",
    "Home Decor",
    "Jewelry & Accessories",
    "Kitchen & Dining",
    "Lifestyle",
    "Music & Instruments",
    "Office Supplies",
    "Other",
    "Pet Supplies",
    "Photography",
    "Shoes & Footwear",
    "Sports & Outdoors",
    "Tech",
    "Toys & Games",
    "Travel & Luggage",
    "Watches",
]


BATCH_SIZE = 100


def validate_config():
    required_vars = {
        "DB_NAME": DB_CONFIG["dbname"],
        "DB_USER": DB_CONFIG["user"],
        "DB_PASS": DB_CONFIG["password"],
    }

    missing = [
        key for key, value in required_vars.items()
        if not value
    ]

    if missing:
        raise EnvironmentError(
            f"Missing database configuration: {', '.join(missing)}"
        )


def validate_categories():
    if not CATEGORIES:
        raise RuntimeError("Category dataset is empty")

    if any(not category.strip() for category in CATEGORIES):
        raise RuntimeError("Empty category name found")

    if len(CATEGORIES) != len(set(CATEGORIES)):
        raise RuntimeError("Duplicate category names found")

    print(f"[INFO] Prepared {len(CATEGORIES)} categories")


def seed_categories():
    connection = None

    try:
        print("[INFO] Connecting to PostgreSQL...")

        connection = psycopg2.connect(**DB_CONFIG)

        with connection:
            with connection.cursor() as cursor:
                now = datetime.now(timezone.utc)

                records = [
                    (category, now, now)
                    for category in CATEGORIES
                ]

                insert_query = """
                    INSERT INTO categories
                        (name, created_at, updated_at)
                    VALUES %s
                    ON CONFLICT DO NOTHING;
                """

                execute_values(
                    cursor,
                    insert_query,
                    records,
                    page_size=BATCH_SIZE
                )

                inserted = cursor.rowcount

                cursor.execute(
                    """
                    SELECT COUNT(*)
                    FROM categories;
                    """
                )

                total = cursor.fetchone()[0]

        print("\n[SUCCESS] Category seeding completed!")
        print(f"[INFO] Newly inserted : {inserted}")
        print(f"[INFO] Total records  : {total}")

    except Exception as error:
        print(f"[ERROR] Database seeding failed: {error}")
        raise

    finally:
        if connection:
            connection.close()


def main():
    try:
        validate_config()
        validate_categories()
        seed_categories()

    except Exception as error:
        print(f"\n[FATAL] {error}")
        sys.exit(1)


if __name__ == "__main__":
    main()


# Run:
# python scripts/inject_categories.py
