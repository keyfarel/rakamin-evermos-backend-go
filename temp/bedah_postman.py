import json

# Konfigurasi file input
filename = 'postman.json'

# Penampung seluruh endpoint
all_endpoints = []

# Membersihkan URL dari variabel dan host Postman
def clean_url_string(url_data):
    if isinstance(url_data, dict):
        url_str = url_data.get('raw', '')
    else:
        url_str = str(url_data)

    trash_words = ["{{host}}", "{{local}}", "http://localhost:8080", "http://localhost:3000"]
    for trash in trash_words:
        url_str = url_str.replace(trash, "")

    if url_str and not url_str.startswith("/"):
        url_str = "/" + url_str

    return url_str

# Mengambil semua endpoint secara rekursif dari collection Postman
def extract_endpoints(items):
    for item in items:
        if 'item' in item:
            extract_endpoints(item['item'])
        elif 'request' in item:
            method = item['request']['method']
            url = clean_url_string(item['request']['url'])

            if not url or url == "/":
                continue

            all_endpoints.append({
                "method": method,
                "url": url
            })

# Mengelompokkan endpoint berdasarkan prefix URL
def categorize_and_print():
    categories = {
        "1. AUTHENTICATION": ["/auth", "/login", "/register"],
        "2. ALAMAT (ADDRESS)": ["/user/alamat"],
        "3. USER PROFILE": ["/user"],
        "4. CATEGORY (ADMIN)": ["/category"],
        "5. TOKO (SHOP)": ["/toko"],
        "6. PRODUCT": ["/product"],
        "7. TRANSACTION": ["/trx"],
        "8. WILAYAH (HELPER)": ["/provcity"],
    }

    sorted_groups = {k: [] for k in categories}
    sorted_groups["9. LAINNYA"] = []

    for ep in all_endpoints:
        matched = False
        for cat_name, keywords in categories.items():
            for kw in keywords:
                if ep['url'].startswith(kw):
                    sorted_groups[cat_name].append(ep)
                    matched = True
                    break
            if matched:
                break

        if not matched:
            sorted_groups["9. LAINNYA"].append(ep)

    for group_name, endpoints in sorted_groups.items():
        if not endpoints:
            continue

        print(f"\n{'='*10} {group_name} {'='*10}")
        endpoints.sort(key=lambda x: (x['url'], x['method']))

        for ep in endpoints:
            print(f"[{ep['method']}] {ep['url']}")

# Proses utama membaca file dan menampilkan hasil
try:
    with open(filename, 'r') as f:
        data = json.load(f)
        print("Mulai merapikan endpoint berdasarkan URL...\n")

        extract_endpoints(data['item'])
        categorize_and_print()

        print(f"\nTotal Endpoint ditemukan: {len(all_endpoints)}")

except FileNotFoundError:
    print(f"Error: File '{filename}' tidak ditemukan.")
except Exception as e:
    print(f"Terjadi error: {e}")