import unittest
import requests
import time
import json
import os
import sys

# --- COLORS & FORMATTING CONFIG ---
class Colors:
    HEADER = '\033[95m'
    BLUE = '\033[94m'
    CYAN = '\033[96m'
    GREEN = '\033[92m'
    WARNING = '\033[93m'
    FAIL = '\033[91m'
    ENDC = '\033[0m'
    BOLD = '\033[1m'

def log_info(msg):
    print(f"{Colors.CYAN}[INFO]{Colors.ENDC} {msg}")

def log_pass(msg):
    print(f"{Colors.GREEN}[PASS]{Colors.ENDC} {msg}")

def log_fail(msg):
    print(f"{Colors.FAIL}[FAIL]{Colors.ENDC} {msg}")

def log_skip(msg):
    print(f"{Colors.WARNING}[SKIP]{Colors.ENDC} {msg}")

def log_header(msg):
    print(f"\n{Colors.HEADER}{Colors.BOLD}{msg}{Colors.ENDC}")

class TestAPI(unittest.TestCase):
    """
    Automated API test suite for the Rakamin E-commerce API.
    Covers ALL scenarios defined in the requirement table.
    """
    BASE_URL = "http://localhost:8080"
    
    # Global Variables
    token_admin = None
    token_user = None
    category_id = None 
    product_id_by_user = None
    address_id_by_admin = None
    trx_id_by_admin = None
    trx_details_by_admin = None

    # Stats Counters
    stats = {
        'total': 0,
        'passed': 0,
        'failed': 0,
        'skipped': 0
    }
    
    @classmethod
    def setUpClass(cls):
        log_header("STEP 1: PERSIAPAN & AUTHENTICATION")
        
        # 1. Login Admin
        try:
            cred = {"email": "user@example.com", "password": "password123"}
            res = requests.post(f"{cls.BASE_URL}/login", json=cred)
            if res.status_code == 200:
                cls.token_admin = res.json().get("data", {}).get("token")
                log_pass("Login Admin Berhasil")
            else:
                log_fail(f"Login Admin Gagal: {res.status_code}")
        except Exception as e:
            log_fail(f"Login Admin Error: {e}")

        # 2. Login User
        try:
            cred = {"email": "user2@example.com", "password": "password123"}
            res = requests.post(f"{cls.BASE_URL}/login", json=cred)
            if res.status_code == 200:
                cls.token_user = res.json().get("data", {}).get("token")
                log_pass("Login User Berhasil")
            else:
                log_fail(f"Login User Gagal: {res.status_code}")
        except Exception as e:
            log_fail(f"Login User Error: {e}")

        # 3. Get Category
        try:
            res = requests.get(f"{cls.BASE_URL}/categories")
            if res.status_code == 200 and res.json().get("data"):
                cls.category_id = res.json()["data"][0]['id']
                log_info(f"Category ID Ditemukan: {cls.category_id}")
            else:
                log_skip("Gagal mendapatkan kategori (Mungkin belum ada data)")
        except:
            pass
        
        log_header("STEP 2: EKSEKUSI TEST CASES")

    @classmethod
    def tearDownClass(cls):
        log_header("FINAL SUMMARY REPORT")
        
        total = cls.stats['total']
        passed = cls.stats['passed']
        failed = cls.stats['failed']
        skipped = cls.stats['skipped']
        
        print(f"Total Test Cases : {total}")
        print(f"{Colors.GREEN}Passed           : {passed}{Colors.ENDC}")
        print(f"{Colors.FAIL}Failed           : {failed}{Colors.ENDC}")
        print(f"{Colors.WARNING}Skipped          : {skipped}{Colors.ENDC}")
        
        success_rate = (passed / total) * 100 if total > 0 else 0
        color = Colors.GREEN if success_rate == 100 else (Colors.WARNING if success_rate > 50 else Colors.FAIL)
        
        print(f"\n{Colors.BOLD}Success Rate     : {color}{success_rate:.1f}%{Colors.ENDC}")
        print("="*40 + "\n")

    def run_test(self, test_id, scenario, test_func):
        TestAPI.stats['total'] += 1
        # Format padding agar rapi
        desc = f"[{test_id}] {scenario}"
        print(f"{desc:<60} ... ", end="", flush=True)
        
        start_time = time.time()
        try:
            test_func()
            duration = (time.time() - start_time) * 1000
            print(f"{Colors.GREEN}PASSED{Colors.ENDC} ({duration:.0f}ms)")
            TestAPI.stats['passed'] += 1
        except unittest.SkipTest as e:
            print(f"{Colors.WARNING}SKIPPED{Colors.ENDC}")
            TestAPI.stats['skipped'] += 1
            # Re-raise to let unittest know
            raise e
        except AssertionError as e:
            print(f"{Colors.FAIL}FAILED{Colors.ENDC}")
            print(f"    └─ Reason: {e}")
            TestAPI.stats['failed'] += 1
            raise e
        except Exception as e:
            print(f"{Colors.FAIL}ERROR{Colors.ENDC}")
            print(f"    └─ System Error: {e}")
            TestAPI.stats['failed'] += 1
            raise e

    # =========================================================================
    #  TEST SCENARIOS
    # =========================================================================

    # --- AUTH TEST ---
    def test_A_AUTH_001_Register_Success(self):
        def logic():
            ts = int(time.time())
            email = f"test_{ts}@example.com"
            payload = {
                "nama": "Test User", "email": email, "kata_sandi": "password123",
                "no_hp": f"0812{ts}", "tgl_lahir": "1995-01-10T00:00:00Z",
                "jenis_kelamin": "Laki-laki", "tentang": "Akun testing",
                "pekerjaan": "Tester", "id_provinsi": "32", "id_kota": "3273"
            }
            res = requests.post(f"{self.BASE_URL}/register", json=payload)
            self.assertEqual(res.status_code, 201)
        self.run_test("AUTH-001", "Register Valid", logic)

    def test_B_AUTH_002_Register_Duplicate(self):
        def logic():
            payload = { "nama": "Dup", "email": "user@example.com", "kata_sandi": "pass", "no_hp": "0899" }
            res = requests.post(f"{self.BASE_URL}/register", json=payload)
            self.assertEqual(res.status_code, 400)
        self.run_test("AUTH-002", "Register Duplicate", logic)

    def test_C_AUTH_003_Login_Success(self):
        def logic():
            cred = {"email": "user2@example.com", "password": "password123"}
            res = requests.post(f"{self.BASE_URL}/login", json=cred)
            self.assertEqual(res.status_code, 200)
            self.assertIsNotNone(res.json().get("data", {}).get("token"))
        self.run_test("AUTH-003", "Login Valid", logic)

    def test_D_AUTH_004_Login_Gagal(self):
        def logic():
            cred = {"email": "user@example.com", "password": "wrong"}
            res = requests.post(f"{self.BASE_URL}/login", json=cred)
            self.assertEqual(res.status_code, 401)
        self.run_test("AUTH-004", "Login Invalid", logic)

    # --- USER PROFILE TEST ---
    def test_E_USR_001_Update_Profile(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_user}", "Content-Type": "application/json"}
            payload = {"nama": "Updated Name", "tentang": "New Bio", "pekerjaan": "New Job"}
            res = requests.put(f"{self.BASE_URL}/api/profile", headers=headers, json=payload)
            self.assertEqual(res.status_code, 200)
            self.assertEqual(res.json().get("data", {}).get("nama"), "Updated Name")
        if not self.token_user: self.skipTest("No Token")
        self.run_test("USR-001", "Update Profile Sendiri", logic)

    def test_F_USR_002_Edit_Profile_Orang(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_user}", "Content-Type": "application/json"}
            res = requests.put(f"{self.BASE_URL}/api/users/1", headers=headers, json={"nama": "Hack"})
            self.assertIn(res.status_code, [403, 404])
        if not self.token_user: self.skipTest("No Token")
        self.run_test("USR-002", "Update Profile Orang (Forbidden)", logic)

    # --- TOKO TEST ---
    def test_G_SHP_001_Edit_Toko_Sendiri(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_user}", "Content-Type": "application/json"}
            payload = {"nama_toko": "Toko Maju Jaya", "url_toko": "http://maju.com"}
            res = requests.put(f"{self.BASE_URL}/api/my-shop", headers=headers, json=payload)
            self.assertEqual(res.status_code, 200)
            self.assertEqual(res.json().get("data", {}).get("nama_toko"), "Toko Maju Jaya")
        if not self.token_user: self.skipTest("No Token")
        self.run_test("SHP-001", "Edit Toko Sendiri", logic)

    def test_H_SHP_002_Edit_Toko_Orang(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_user}", "Content-Type": "application/json"}
            res = requests.put(f"{self.BASE_URL}/api/shops/1", headers=headers, json={"nama_toko": "Hack"})
            self.assertIn(res.status_code, [403, 404])
        if not self.token_user: self.skipTest("No Token")
        self.run_test("SHP-002", "Edit Toko Orang (Forbidden)", logic)

    # --- CATEGORY TEST ---
    def test_I_CAT_001_Admin_Create_Category(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_admin}"}
            payload = {"nama_category": f"Cat {int(time.time())}"}
            res = requests.post(f"{self.BASE_URL}/api/admin/categories", headers=headers, json=payload)
            self.assertEqual(res.status_code, 201)
        if not self.token_admin: self.skipTest("No Admin Token")
        self.run_test("CAT-001", "Create Category (Admin)", logic)

    def test_J_CAT_002_User_Create_Category(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_user}"}
            res = requests.post(f"{self.BASE_URL}/api/admin/categories", headers=headers, json={"nama_category": "Fail"})
            self.assertEqual(res.status_code, 403)
        if not self.token_user: self.skipTest("No User Token")
        self.run_test("CAT-002", "Create Category (User)", logic)

    # --- ADDRESS TEST ---
    def test_K_ADDR_001_Add_Alamat_Valid(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_user}"}
            payload = {
                "judul_alamat": "Home", "nama_penerima": "Budi", "no_hp": "081",
                "detail_alamat": "Jl A", "province_id": "32", "city_id": "3273",
                "district_id": "3273080", "village_id": "3273080001"
            }
            res = requests.post(f"{self.BASE_URL}/api/my-addresses", headers=headers, json=payload)
            self.assertEqual(res.status_code, 201)
        if not self.token_user: self.skipTest("No Token")
        self.run_test("ADDR-001", "Add Alamat Valid", logic)

    def test_L_ADDR_002_Del_Alamat_Orang(self):
        def logic():
            # Admin create
            h_admin = {"Authorization": f"Bearer {self.token_admin}"}
            payload = {
                "judul_alamat": "Target", "nama_penerima": "Adm", "no_hp": "081",
                "detail_alamat": "Jl B", "province_id": "32", "city_id": "3273",
                "district_id": "3273080", "village_id": "3273080001"
            }
            r1 = requests.post(f"{self.BASE_URL}/api/my-addresses", headers=h_admin, json=payload)
            target_id = r1.json().get("data", {}).get("id") if r1.status_code == 201 else 999
            
            # User delete
            h_user = {"Authorization": f"Bearer {self.token_user}"}
            r2 = requests.delete(f"{self.BASE_URL}/api/my-addresses/{target_id}", headers=h_user)
            self.assertIn(r2.status_code, [403, 404])
        self.run_test("ADDR-002", "Del Alamat Orang (Forbidden)", logic)

    def test_M_ADDR_003_Add_Alamat_Invalid(self):
        def logic():
            headers = {"Authorization": f"Bearer {self.token_user}"}
            payload = { "judul_alamat": "Fail", "province_id": "99", "city_id": "99" }
            res = requests.post(f"{self.BASE_URL}/api/my-addresses", headers=headers, json=payload)
            self.assertEqual(res.status_code, 400)
        if not self.token_user: self.skipTest("No Token")
        self.run_test("ADDR-003", "Add Alamat Invalid", logic)

    # --- PRODUCT TEST ---
    def test_N_PROD_001_Upload_Product(self):
        def logic():
            self.assertIsNotNone(self.category_id, "No Cat ID")
            meta = {
                "category_id": self.category_id, "nama_produk": f"Prod {int(time.time())}",
                "harga_reseller": 10000, "harga_konsumen": 15000, "stok": 100, "deskripsi": "Desc"
            }
            h = {"Authorization": f"Bearer {self.token_user}"}
            
            if not os.path.exists('tests/test_image.txt'):
                with open('tests/test_image.txt', 'w') as f: f.write("dummy")
            
            with open('tests/test_image.txt', 'rb') as f:
                files = {'photos': ('test.txt', f)}
                res = requests.post(f"{self.BASE_URL}/api/my-products", headers=h, files=files, data={'product_data': json.dumps(meta)})
            
            self.assertEqual(res.status_code, 201)
            TestAPI.product_id_by_user = res.json().get("data", {}).get("id")
        if not self.token_user: self.skipTest("No Token")
        self.run_test("PROD-001", "Upload Product", logic)

    def test_O_PROD_002_Filter_Pagination(self):
        def logic():
            res = requests.get(f"{self.BASE_URL}/products?limit=2")
            self.assertEqual(res.status_code, 200)
            data = res.json().get("data", {}).get("data", [])
            self.assertLessEqual(len(data), 2)
        self.run_test("PROD-002", "Filter & Pagination", logic)

    def test_P_PROD_003_Edit_Produk_Orang(self):
        def logic():
            h = {"Authorization": f"Bearer {self.token_admin}", "Content-Type": "application/json"}
            url = f"{self.BASE_URL}/api/my-products/{self.product_id_by_user}"
            res = requests.put(url, headers=h, json={"nama_produk": "Hack"})
            self.assertIn(res.status_code, [403, 404])
        if not (self.token_admin and self.product_id_by_user): self.skipTest("Skip")
        self.run_test("PROD-003", "Edit Produk Orang (Forbidden)", logic)

    def test_Q_PROD_004_Checkout_Stok_0(self):
        def logic():
            # 1. Stok -> 1
            h_user = {"Authorization": f"Bearer {self.token_user}", "Content-Type": "application/json"}
            url = f"{self.BASE_URL}/api/my-products/{self.product_id_by_user}"
            requests.put(url, headers=h_user, json={"stok": 1, "nama_produk": "Tipis", "harga_konsumen":15000, "category_id":self.category_id})
            
            # 2. Alamat Admin
            h_admin = {"Authorization": f"Bearer {self.token_admin}"}
            p_addr = {"judul_alamat": "Adm", "province_id":"32", "city_id":"3273", "district_id":"3273080", "village_id":"3273080001", "nama_penerima":"A", "no_hp":"1", "detail_alamat":"A"}
            r_addr = requests.post(f"{self.BASE_URL}/api/my-addresses", headers=h_admin, json=p_addr)
            TestAPI.address_id_by_admin = r_addr.json().get("data", {}).get("id")

            # 3. Buy 2 (Fail)
            p_trx = {"alamat_id": self.address_id_by_admin, "cart_items": [{"product_id": self.product_id_by_user, "kuantitas": 2}]}
            r_trx = requests.post(f"{self.BASE_URL}/api/transactions", headers=h_admin, json=p_trx)
            self.assertEqual(r_trx.status_code, 400)
            self.assertIn("stock", r_trx.json().get("message", "").lower())
        if not (self.token_user and self.token_admin and self.product_id_by_user): self.skipTest("Skip")
        self.run_test("PROD-004", "Checkout Stok Kurang", logic)

    # --- TRX TEST ---
    def test_R_TRX_001_Checkout_Success(self):
        def logic():
            # 1. Restock
            h_user = {"Authorization": f"Bearer {self.token_user}", "Content-Type": "application/json"}
            requests.put(f"{self.BASE_URL}/api/my-products/{self.product_id_by_user}", headers=h_user, json={"stok": 50, "nama_produk": "Ready", "harga_konsumen":15000, "category_id":self.category_id})
            
            # 2. Checkout
            h_admin = {"Authorization": f"Bearer {self.token_admin}"}
            p_trx = {"alamat_id": self.address_id_by_admin, "cart_items": [{"product_id": self.product_id_by_user, "kuantitas": 2}]}
            r_trx = requests.post(f"{self.BASE_URL}/api/transactions", headers=h_admin, json=p_trx)
            self.assertEqual(r_trx.status_code, 201)
            
            TestAPI.trx_details_by_admin = r_trx.json().get("data", {})
            TestAPI.trx_id_by_admin = self.trx_details_by_admin.get("id")
        if not (self.token_user and self.address_id_by_admin): self.skipTest("Skip")
        self.run_test("TRX-001", "Checkout Success", logic)

    def test_S_TRX_002_Price_Integrity(self):
        def logic():
            # 1. Get original
            d = self.trx_details_by_admin.get('details', [])
            if not d: self.skipTest("No details")
            orig = d[0].get('LogProduk', {}).get('harga_konsumen', 0) if 'LogProduk' in d[0] else d[0].get('product_snapshot', {}).get('harga_konsumen', 0)
            
            # 2. Raise Price
            h_user = {"Authorization": f"Bearer {self.token_user}", "Content-Type": "application/json"}
            requests.put(f"{self.BASE_URL}/api/my-products/{self.product_id_by_user}", headers=h_user, json={"harga_konsumen": int(orig + 50000), "stok":40, "nama_produk":"Mahal", "category_id":self.category_id})
            
            # 3. Check History
            h_admin = {"Authorization": f"Bearer {self.token_admin}"}
            r = requests.get(f"{self.BASE_URL}/api/my-transactions", headers=h_admin)
            data = r.json().get("data", {})
            lst = data.get("data", []) if isinstance(data, dict) else data
            
            trx = next((t for t in lst if t['id'] == self.trx_id_by_admin), None)
            self.assertIsNotNone(trx)
            
            td = trx.get('details', [])[0]
            log_price = td.get('LogProduk', {}).get('harga_konsumen', 0) if 'LogProduk' in td else td.get('product_snapshot', {}).get('harga_konsumen', 0)
            
            self.assertEqual(log_price, orig)
        if not self.trx_id_by_admin: self.skipTest("Skip")
        self.run_test("TRX-002", "Price Integrity (Snapshot)", logic)

    def test_T_TRX_003_Intip_Trx_Orang(self):
        def logic():
            h_user = {"Authorization": f"Bearer {self.token_user}"}
            r = requests.get(f"{self.BASE_URL}/api/my-transactions", headers=h_user)
            self.assertEqual(r.status_code, 200)
            data = r.json().get("data", {})
            lst = data.get("data", []) if isinstance(data, dict) else data
            ids = [t['id'] for t in lst]
            self.assertNotIn(self.trx_id_by_admin, ids)
        if not self.trx_id_by_admin: self.skipTest("Skip")
        self.run_test("TRX-003", "Intip Trx Orang (Forbidden)", logic)

if __name__ == '__main__':
    # Verbosity 0 supaya unittest bawaan tidak print "ok/fail" yang numpuk
    unittest.main(verbosity=0, failfast=False)