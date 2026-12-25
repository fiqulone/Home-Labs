import argparse
import hashlib
import fcntl
import os
import platform
import shutil
import tempfile
from pathlib import Path

PANEL_VERSION = 118
KNOWN_VERSIONS = [40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 105, 106]
KNOWN = ", ".join("v"+str(n) for n in KNOWN_VERSIONS)
parser = argparse.ArgumentParser(description="Pasang atau lepaskan biner Home Labs v%d untuk pengguna Linux saat ini." % PANEL_VERSION)
parser.add_argument("--unit", action="store_true", help="Pasang unit systemd pengguna tanpa menjalankannya")
parser.add_argument("--power", dest="power", action="store_true", default=None, help="Dengan --unit: izinkan restart/shutdown dari panel (Environment=HL_POWER=1). Bawaan nonaktif, tetap perlu izin OS untuk systemctl tanpa dialog, jangan di server bersama")
parser.add_argument("--no-power", dest="power", action="store_false", help="Dengan --unit: matikan izin restart/shutdown secara eksplisit (Environment=HL_POWER=0, mengalahkan panel.env)")
parser.add_argument("--hostname", dest="hostname", action="store_true", default=None, help="Dengan --unit: izinkan panel mengubah hostname OS (Environment=HL_HOSTNAME=1). Bawaan nonaktif, tetap perlu izin OS untuk hostnamectl tanpa dialog")
parser.add_argument("--no-hostname", dest="hostname", action="store_false", help="Dengan --unit: matikan izin mengubah hostname secara eksplisit (Environment=HL_HOSTNAME=0, mengalahkan panel.env)")
actions = parser.add_mutually_exclusive_group()
actions.add_argument("--upgrade",action="store_true",help="Ganti biner "+KNOWN+" menuju v%d, simpan salinan sebelumnya" % PANEL_VERSION)
actions.add_argument("--rollback", choices=["v"+str(n) for n in KNOWN_VERSIONS], help="Pulihkan biner lama terverifikasi dari v%d" % PANEL_VERSION)
actions.add_argument("--remove", action="store_true", help="Lepaskan biner dan unit yang masih cocok dengan paket ini")
args = parser.parse_args()
if (args.power is not None or args.hostname is not None) and not args.unit:
    parser.error("--power/--no-power dan --hostname/--no-hostname memerlukan --unit karena pilihan disimpan sebagai Environment= pada unit. Tidak ada yang diubah.")
if (args.power is not None or args.hostname is not None) and (args.rollback or args.remove):
    parser.error("--power/--no-power dan --hostname/--no-hostname tidak dapat digabung dengan --rollback atau --remove. Rollback mempertahankan unit dan pilihan lama apa adanya. Tidak ada yang diubah.")
arch = {"x86_64": "amd64", "aarch64": "arm64", "arm64": "arm64"}.get(platform.machine())
if platform.system() != "Linux" or not arch:
    parser.error("Perlu Linux AMD64 atau ARM64")
os.umask(0o077)
project = Path(__file__).resolve().parents[1]
home = Path.home()
config = Path(os.environ.get("XDG_CONFIG_HOME", home / ".config"))
binary = home / ".local/bin/homelabs"
unit = config / "systemd/user/homelabs.service"
state = config / "homelabs"
rel = "build/homelabs-linux-" + arch
source = project / rel
entries = []
sums = project / "SHA256SUMS"
for line in (sums.read_text().splitlines() if sums.is_file() and not sums.is_symlink() else []):
    parts = line.split()
    if len(parts) == 2 and parts[1].lstrip("*") in (rel, "./"+rel):
        entries.append(parts[0])
expected = entries[0] if len(entries) == 1 and len(entries[0]) == 64 and all(c in "0123456789abcdef" for c in entries[0]) else None
if expected is None and not args.remove:
    parser.error("SHA256SUMS tidak memuat tepat satu checksum biner v%d yang sah untuk %s. Paket tidak cocok, tidak ada yang diubah." % (PANEL_VERSION, rel))
def unit_content(power, hostname):
    lines = ["[Unit]", "Description=Home Labs", "After=network.target docker.service", "", "[Service]", "Type=simple", "EnvironmentFile=-%E/homelabs/panel.env"]
    if power is not None:
        lines.append("Environment=HL_POWER=" + ("1" if power else "0"))
    if hostname is not None:
        lines.append("Environment=HL_HOSTNAME=" + ("1" if hostname else "0"))
    lines += ["ExecStart=%h/.local/bin/homelabs", "Restart=on-failure", "RestartSec=15s", "UMask=0077", "TimeoutStopSec=30s", "", "[Install]", "WantedBy=default.target", ""]
    return "\n".join(lines).encode()

variants = {unit_content(p, h): (p, h) for p in (None, True, False) for h in (None, True, False)}

def digest(path):
    with path.open("rb") as f:
        h = hashlib.sha256()
        for chunk in iter(lambda: f.read(1048576), b""):
            h.update(chunk)
        return h.hexdigest()

v106={'amd64': '2b692bdbd91a21ace440c0315e5ffd2836bf4b8e6339f2972ca1e60ce8e725d8', 'arm64': '626a14cdd10cf93b455e9d1371c71d762a0ca79b58a2bd18c57ee3a106d80fd9'}[arch]
v105={'amd64': '66f2c285bc5cdc0879e5779fda78eb874c45d45721592fbe4a339e926604412d', 'arm64': 'e11a83fc74c8b96112f75d34529e32550a9102d0fcb09c1168b78e92faf60cab'}[arch]
v102={'amd64': '730d1308a4d3ab0d0ff41fbeab938224bdc5bc3e95788f5efc96038dc5749d90', 'arm64': '9a367bcb172dcca4c6d2b99d3dc464247d1adea661c913fef6f234851cd4375e'}[arch]
v101={'amd64': '9bb489b89d1f02c6411f7966db105110297761c2cd18b246aa77f4b685cae932', 'arm64': '5cc6ddd7292f8575da8dafd0534158f67b21bea8350753bf74f1a5e7217b2f87'}[arch]
v100={'amd64': '0e9250d53b658950600958f9b9b5c6fbd66ad2fc27086ffd829fa8b901bd173e', 'arm64': '04c6f7464ec684be55f50f1d196963507beb0e717c54accdbcdc9765c7415d1b'}[arch]
v99={'amd64': 'd04f3db44317fa6ee4e0cb54542b41d15fb383be520bffcb8096a5a7c9d2b79d', 'arm64': '3c0bd465bf81eb3d14527b0fcf7b17bccf427f6491a6382af22606245db2ca0d'}[arch]
v98={'amd64': '272c055553d69255891efde704f34a999e61f5b957c061623921bd3105adb7b7', 'arm64': '742c51e2e546fbeac395ab9aa25ea7acf4c3dcb2dfc6b5d77000669668e315c8'}[arch]
v97={'amd64': '1409c7aba275f6ad7acda92704efc8e256840c3dfd811ac17c2bdd66f1510bbd', 'arm64': '0d7c7f5ef3ee02861787ab3b598b2b0120c5ffda85d497c0a15a16d5ab849cf6'}[arch]
v96={'amd64': 'c00049303c9b721ad676a84215939935b87ab7b07e0b9992570da0864f978d8e', 'arm64': 'fe847ee5054a4beba8edb1226438789f8ccd0ae3aea7af5fc36d7a1839fab53d'}[arch]
v95={'amd64': 'e6917f2398bee455658c4fc270b2e577fdcc9260f65e360972e4e31d0440bc73', 'arm64': '96ac1e53b9095d06abb8e80c2c7c9f86d0417524e9d905f98da85d359dcf90b6'}[arch]
v94={'amd64': '6ddcf35551c5e427eec1aebbe94082f82b773af425c9d3204a5126c9e0a454da', 'arm64': '940672684d7f14ab10479eecd07687cd38af5bf608fc43b354e8966bf053f65f'}[arch]
v93={'amd64': '4a462240ff3b04445ea005cc84fdc8de01cb83de18e5620e95bd7be4b98cefe3', 'arm64': 'ae9dc43d1302d8b7cda3ed644710ec1d91f77b1e71e99fead1bda1a1b30fbdc7'}[arch]
v92={'amd64': '64ccf2fdff767ca9916f77193290b2c47c711bcfd5d8a59d1432e0972c7a5882', 'arm64': 'f25bb29114bc4a9f2a42e35f296410bc7a0721a72cc4164c241ac74d287e6a75'}[arch]
v91={'amd64': '4eb5d7c57c90448ae81b62295d11dcb40066ddcdd4947e0f2b9b8482196ea6e7', 'arm64': 'a2251687a395b3cbadf93b3efb4ae6a30079f1fc114802e5f0fdb6f0e5416b7c'}[arch]
v90={'amd64': 'bb868cf0ad1b9ca6eae33534423a036e568298d6c1b59f35accf22a71a52e04d', 'arm64': 'ff239da94f3f17115b15ca9d1ee2960f72477d0ae2d3e90abf4993843ed380b7'}[arch]
v89={'amd64': 'a49729195f045d815e4cc54d1a8549e89ad2c9fe5f168f8e07cd5f88ef28fa39', 'arm64': 'e20d08bc970ab9f49522acd4d0ee59314e2b75b3559cf5e780dff37b1867a95f'}[arch]
v88={'amd64': '7a94fb7992b13ec5aa7ce96559154687397107a8b652da66dc7b3626687f9246', 'arm64': 'f98499761dd6f06e682b08876b7d79ce5de63b15eafdd63a35565410f29b64db'}[arch]
v87={'amd64': 'cacd11e3306e1bad4a48bbaab58ae72d07e0badef0a681aac1ad708637c6cf72', 'arm64': '5de88213e99c9610e4b268cdd32c423031253138c10fedfb3e671418b9a49a46'}[arch]
v86={'amd64': '0f31782f495f04c7dcf007dd32027fe9db0f1945609d4b43147d80ab42685c58', 'arm64': '011b4458bf246c4b4af863f7db0e267d4a92b6358ea8cb79c418cccaf6506ac4'}[arch]
v85={'amd64': '600cf71e316517d96041d387f0cc2fe8dcf4b0286968a081c365b9bf63761647', 'arm64': 'e5712f3582b2b4ecee63c571a91c4f07bf7d9b5f5c054d6b4b67e8a969d257d2'}[arch]
v84={'amd64': 'd4ad3265dd5d645e997d6597dffa910a16a9576604a3e2d9d4d1941e798416c7', 'arm64': '2553a6ba3e5801541767cf2e546f2c4f4e77d09a74777d208b98443d7d2a9f87'}[arch]
v83={'amd64': 'd2832d151bcfc11239c58d0c64ff121a1d672a5b1d7cc6764e93835e5ca79e4a', 'arm64': '139a883b20fb29f1b8b1d7b2fa67de551e9e40ba55052de5a9e1a4c6d0c92530'}[arch]
v82={'amd64': 'd104b2fcb474cc9ce302868e79905b96c51d19c0b8891e4bdfb6b25e16bf3d9f', 'arm64': 'd7e68c6dbb2b53ca4dfc69f9db162d08733470665d5a57e23f66b6354053b98b'}[arch]
v81={'amd64': 'ec12d58c58c7e0a821303687b35f8081061333bfd9e8064ef863e8a60bc62776', 'arm64': '3deffa55473dd56e46911c3282c2698d397b75c2106289f37ff6ed49128fcf2b'}[arch]
v80={'amd64': '414f0da0fbaac5e21f55fe7828af47b94b40fcbbc803780f2ca8e9d5ae398dcd', 'arm64': 'a38c050bdca55a1dd7d8b6426442ccead4a04526c2c1ad96e7912f48d9545f8e'}[arch]
v79={'amd64': 'd8ae6282374f1ac198dbea7417d19c8a4f1fb29742de5d4d683cfc4193bd1a2e', 'arm64': '9581a94312b1b190b260249de48f83802eafffed2e4ecac0a5ab3f9a10bf0017'}[arch]
v78={'amd64': '1db6754f558de031de6bd34462ab422f6e4784336175e6729c55b7c320cdc407', 'arm64': 'f92b85eb9e40f87a0104cadd1f7c22f2febf9ff4ecea46271701b91c23f07dd9'}[arch]
v77={'amd64': 'f8b36579103f3e99146615a3da9f44301d805c6d6e294377d96a4680dd3c9d8f', 'arm64': '21a83ce6bba9cfaa0dbf81d466a206f8cd3e3f004f90d8e6fabf8cba72dbc228'}[arch]
v76={'amd64': 'ccb76e14f97ac7ebef8b572cb5eb0bf593916ddc28f0797f6566667c153b1439', 'arm64': '0a05786df58642173d2da73350d54539fd55ec0c77b67e143247bc454fcfec52'}[arch]
v75={'amd64': 'e217280cb5e3e241b191f200d4bf8ab872cba275ef7144634ca84cd5ab63fed1', 'arm64': '7ce52d1fb353e4c5c3b17753aa1c25524aa4807c1ea0e6062b1bba462dec1262'}[arch]
v74={'amd64': 'fc9e66b9e63c81e79a42c294e3041f64a2a23aa1e89b8290083843bad2f8996e', 'arm64': '8ad55f583e60b9737ddaefcf10a73b0d1317c8efaee807f87a8242537c126c15'}[arch]
v73={'amd64': '7f877df52cc17d91405a130e92a2292b8da20fa13469efd5fc075f2ae0c3bbd2', 'arm64': '207198d9efcc12ffa88016e6fa1c025ab2497da04db563c02f9256d9d54fcec8'}[arch]
v72={'amd64': 'f095e4e4e95a4c8e17302c0b03347c0186764139944a06aca275ec59a7da64d6', 'arm64': '51a20a9db0fc18d2daba71c9a5e959850a5ebc04a024893330c028097036147d'}[arch]
v71={'amd64': '156a381c938f8c656b7d958a2b9439afadcc97ddeb3922ae6033f7da791bf16c', 'arm64': 'f11e3954258cf37a6b74170c4d3e4d31829b7cacf80c82b4ba2ef5c63147b7c7'}[arch]
v70={'amd64': 'adc15353e93aebb3aec3b4f27ad8e48dcf0b44497fa85304e044b25af4b66bb8', 'arm64': '66b9f2ce2531167d21c70f7008a804a9360b9cd5c659498b30634f845e61babb'}[arch]
v69={'amd64': '401a8b286b93b2018ad5ce0015db22faae51acf844d6d446d85fe8bc8230848b', 'arm64': '8d71beb1f794d04381e356af74fb8e04b6a39688ed13d9a946fe03007a3ce33c'}[arch]
v68={'amd64': '20d3d2252594f29e32b07cf5d5826c553c608496939bca7fd5553fdaf58a734e', 'arm64': '44a26d1384d0570691ca11e1fae7b9237d215ada4c9ba668531f6223f0e494ec'}[arch]
v67={'amd64': 'ed7965b7b472641d75157164dd0b61444a1301518505f2160d0117e802cf60db', 'arm64': 'a039d6e582515d10de354906d5af2eef851d3daf599901777d10bb24e6c1c3d6'}[arch]
v66={'amd64': '3a0e8877c6729994c586ac3bfefca1e061306af5f0a8cef39c8d5e937cf04a31', 'arm64': '70bd6622d605384684b15fac3c8c7c9ffbcf51fb46a9a2d6f5200d7400aa601d'}[arch]
v65={'amd64': 'c21929188da90677f9171638dc9c8f853a62abfe01a111bcd0f4e383f22ba409', 'arm64': '924002292d5206ab9947a5f186ce54e9cfbdabd6fc67800d2bd92afdc1d73ad8'}[arch]
v64={'amd64': '195e7a3584e5612fb8f280928118c938fea0de4df5a6eba61b21b847284812dc', 'arm64': 'c705a7ae8b4b85b4f8deb75fd31699521463a78d51a7ae9d49cacfffa0e9a15b'}[arch]
v63={'amd64': '68a3338372baddd0450abb822c0701a0850d02b5eb9303958c8d93bebbdd1092', 'arm64': 'd4039287c8749a1d66857a2ef676ef755b1d4c6a46c472efb36921a98c7aceab'}[arch]
v62={'amd64': 'b977be865f2a3e8809bd113888751b9e61c814a6d57c9358bbbe2a4d4996eed1', 'arm64': '65906f68c15c1a319bba8f877cc2c11ca1e2c5979a52f26ecae527c44e4d946a'}[arch]
v61={'amd64': '2b9fa38e2c20870954d486be80921d6a8d511bd3af0e3bdc59f02e1462146015', 'arm64': 'a55eacaaa7b31ec170a2910de81b0045f97e59dc1f09d751bf5970a41949502d'}[arch]
v60={'amd64': '6c8af26969b35caa58edbbf228ea24b951eaf7c54c5be2428cc60e0abce6be8e', 'arm64': '67198394f48d1b65d0d4b75e266f453947f856f56f3c591794032194e08ccbfd'}[arch]
v59={'amd64': 'da3cb2a025722ec75f55eb61e62fedfefbacac9bae3e54ad17a8d3e23039dbcc', 'arm64': '44c090d4ce5499817c65234d71e4fbc68c18b094fdd9123ded3573a960184afc'}[arch]
v58={'amd64': '821a520588462f854af2b642386d9b8ebe637b952511a4c20c705c4c7b2bccdc', 'arm64': 'ff9669567f8209afe753c2be9a193cf14ba54481ab69893a4c9285f93a372acd'}[arch]
v57={'amd64': '8719c1a11368fdac63c78edde8dc914c07b2c8320b3cbf4591292b6be1b34370', 'arm64': '6d67d636b6dd2aae8e98f3812da1f038a6b4d2762bfdff395370072fc7c9eee1'}[arch]
v56={'amd64': 'dfeca2a5883518c08ee223343405ff8b8488e9aa46224107bf69ab937668bf75', 'arm64': 'a6ffbc81f70088e0c164bbbc7c1294afc4092de3ec6ffc50fa67590c2ca2f545'}[arch]
v51={'amd64': 'f2221e8584c84cf7b91c1ac0d22279cfe929ad8d50abbb36fd06753b94b9875e', 'arm64': '61eb213aa77ead9d99470605cc49e5905608c4f589c6df9674b7db43939a5cf1'}[arch]
v50={'amd64': 'd43c4bcd5fc3cb4ac09ff4fd015165309d5c666d937863f4ba84b177c1328d91', 'arm64': '8f43998c9db9c3bdf284c8ec6e7ec86d924482a628650f601480ac3787d2b40a'}[arch]
v49={'amd64': 'a806094234b621373c53a6c18a5cc17efca0c6192226ef63c228a7b9db52b4c2', 'arm64': 'aed44024228b2e74a5764a6836c8e1fd3207ee6eda3a63507213fdde14b04c7f'}[arch]
v48={'amd64': '13c90f282f7f603e12b0d0b3805ac06429a598b9ccbf0c6c23519b835ca6c0c7', 'arm64': '49df541d6478f9919357e5bcda92823b8203fe6eb72d82c9ecd4b4679ccde616'}[arch]
v47={'amd64': '2765b115494bbbc3600202eb7700867ef1786dad4029bd80544640ccaeedbcc5', 'arm64': '1cced46e2322b48b1d4f2e891f27f096e8f7715c98f2e295c81d1126a13a6444'}[arch]
v46={'amd64': '1b3d9d190d15a156db9f90b2f649ef5e1efc47b47444d42c4b9eb8552d2c0c18', 'arm64': 'ecbfabd6e246408410ba767944c5146d967a8128d558187c38c36d3830aa6988'}[arch]
v45={'amd64': '77e236cebad0d65d730ad01b001acf20ba3cb4077e0b4ce365704658c6b0ddee', 'arm64': 'e37651e1d998137d0b43148259af71c6fa557de792a101e26afa166df0ed9c5e'}[arch]
v44={"amd64": "c5a35e33a3df9b7a0ecebe72f3762bafd1f044cda34de7cc9d305a14c7e94033", "arm64": "63186a9ee396ef35f9cbfcc7f60944f2e326afa1084e604d76c27997df8061f9"}[arch]
v43={"amd64": "b3f9093f0b499acc0020c1c652452c312c35b79206a7aee896e831e99564782b", "arm64": "9d089003129b351d55de4a5d62e56fbe51dec803994f3801fb0bd4e38ea9cf89"}[arch]
v42={"amd64":"605e3a6ee32b56d1abc61af3b1989590fbd2ba0e7c75adaaa2629dc2eef91659","arm64":"0f3aadf93bc59005b15732d7d39a47b8311de97e133421cddb4fe626fb6b61f6"}[arch]
v41={"amd64":"ccd20eecd4860b405b4cc4d88145d5da1ece4c940291b59d43f485d7ce0e4a20","arm64":"4418262c3ba00508d6d690364aa9b45885754893496593ab145e47adee13eeca"}[arch]
v40 = {"amd64":"a77e99fcc73a76e9d41312a0a822833c338fd7b1b913f4a6a41cbae94968092f","arm64":"230f55974834899be5a0e2a106f38c106ab429213e7642a91cbde51bf533a6f1"}[arch]

def sync(folder):
    fd = os.open(folder,os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)

def publish(target, data, upgrade=False, replace_from=None):
    target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=target.parent) as tmp:
        path = Path(tmp) / target.name
        if data is None:
            shutil.copyfile(source, path)
            if digest(path) != expected:
                parser.error("Checksum biner berbeda")
            path.chmod(0o700)
        else:
            path.write_bytes(data)
        with path.open("rb") as f:
            os.fsync(f.fileno())
        if upgrade:
            if not previous.exists():
                os.link(target,previous,follow_symlinks=False)
                sync(target.parent)
            if previous.is_symlink() or not previous.is_file() or digest(previous)!=old or target.is_symlink() or digest(target)!=old:
                parser.error("Salinan versi lama tidak cocok. Biner lama dipertahankan.")
            os.replace(path,target)
        elif replace_from is not None:
            if target.is_symlink() or not target.is_file() or target.read_bytes() != replace_from:
                parser.error("Unit berubah selama instalasi. Konfigurasi lama dipertahankan.")
            os.replace(path, target)
        else:
            os.link(path, target)
        sync(target.parent)

lock = os.open(home, os.O_DIRECTORY)
try:
    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
except BlockingIOError:
    parser.error("Instalasi lain sedang berjalan.")
if binary.is_symlink() or binary.exists() and not binary.is_file():
    parser.error("Tujuan bukan berkas biasa.")
current = digest(binary) if binary.exists() else None
versions = {v40:"v40",v41:"v41",v42:"v42",v43:"v43",v44:"v44",v45:"v45",v46:"v46",v47:"v47",v48:"v48",v49:"v49",v50:"v50",v51:"v51",v56:"v56",v57:"v57",v58:"v58",v59:"v59",v60:"v60",v61:"v61",v62:"v62",v63:"v63",v64:"v64",v65:"v65",v66:"v66",v67:"v67",v68:"v68",v69:"v69",v70:"v70",v71:"v71",v72:"v72",v73:"v73",v74:"v74",v75:"v75",v76:"v76",v77:"v77",v78:"v78",v79:"v79",v80:"v80",v81:"v81",v82:"v82",v83:"v83",v84:"v84",v85:"v85",v86:"v86",v87:"v87",v88:"v88",v89:"v89",v90:"v90",v91:"v91",v92:"v92",v93:"v93",v94:"v94",v95:"v95",v96:"v96",v97:"v97",v98:"v98",v99:"v99",v100:"v100",v101:"v101",v102:"v102",v105:"v105",v106:"v106"}
old = current if current in versions else None
version = versions.get(current)
previous = binary.with_name("homelabs."+version) if version else None
if not args.remove and not args.rollback and (source.is_symlink() or not source.is_file() or digest(source) != expected):
    parser.error("Biner paket tidak cocok dengan checksum v%d di SHA256SUMS. Tidak ada yang diubah." % PANEL_VERSION)
if args.upgrade and current != expected and not version:
    parser.error("Upgrade memerlukan biner resmi "+KNOWN+" untuk menuju v%d. Biner terpasang tidak dikenal, dipertahankan." % PANEL_VERSION)
if current and current != expected and not args.upgrade and not (args.remove and version):
    parser.error("Biner berbeda dari paket v%d. Untuk %s hentikan layanan lalu gunakan --upgrade." % (PANEL_VERSION, KNOWN))
if args.upgrade and previous and previous.is_symlink():
    parser.error("Lokasi salinan lama berupa tautan.")
if args.upgrade and version and current != expected and previous.exists() and (not previous.is_file() or digest(previous) != old):
    parser.error("Salinan versi lama tidak cocok. Biner lama dipertahankan.")
existing_unit = None
desired_unit = None
power = None
hostname = None
if args.unit:
    if unit.is_symlink() or unit.exists() and not unit.is_file():
        parser.error("Unit pengguna berbeda. Konfigurasi lama dipertahankan.")
    if unit.exists():
        existing_unit = unit.read_bytes()
        if existing_unit not in variants:
            parser.error("Unit pengguna berbeda. Konfigurasi lama dipertahankan.")
        power, hostname = variants[existing_unit]
    if args.power is not None:
        power = args.power
    if args.hostname is not None:
        hostname = args.hostname
    desired_unit = unit_content(power, hostname)
if args.rollback:
    saved = binary.with_name("homelabs."+args.rollback)
    if current != expected or saved.is_symlink() or not saved.is_file():
        parser.error("Periksa biner v%d dan salinan versi yang dipilih." % PANEL_VERSION)
    source = saved
    previous = binary.with_name("homelabs.v"+str(PANEL_VERSION))
    old = current
    expected = digest(saved)
    if versions.get(expected) != args.rollback:
        parser.error("Salinan lama berubah.")
    publish(binary, None, True)
    print("Biner dipulihkan ke", args.rollback, "tanpa mengubah state atau volume.")
    print("Unit dan pilihan HL_POWER/HL_HOSTNAME dipertahankan apa adanya.")
elif args.remove:
    if args.unit and unit.exists():
        unit.unlink()
    if binary.exists():
        binary.unlink()
    print("Biner dilepas. State dan seluruh data dipertahankan.")
else:
    if args.unit and desired_unit != existing_unit:
        if existing_unit is None:
            publish(unit, desired_unit)
        else:
            publish(unit, desired_unit, replace_from=existing_unit)
    if args.upgrade and version and current != expected:
        publish(binary,None,True)
        print("Salinan versi lama disimpan di",previous)
    if not binary.exists():
        publish(binary, None)
    print("Biner Home Labs v%d tersedia di" % PANEL_VERSION, binary)
    print("Lokasi state bawaan", state)
    if args.unit:
        print("Unit tersedia di", unit, "dan belum diaktifkan oleh installer.")
        for label, value in (("HL_POWER (restart/shutdown)", power), ("HL_HOSTNAME (ubah hostname)", hostname)):
            print(label + ":", "aktif" if value else "nonaktif eksplisit" if value is False else "nonaktif bawaan")
        if power or hostname:
            print("Peringatan: izin aktif tetap memerlukan izin OS untuk systemctl/hostnamectl tanpa dialog. Jangan aktifkan di server bersama.")
        if desired_unit != existing_unit:
            print("Jalankan systemctl --user daemon-reload lalu restart layanan agar perubahan unit berlaku.")
