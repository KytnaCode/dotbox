# git2go latest version needs libgit2 1.5.0.
{
  stdenv,
  cmake,
  pkg-config,
  libssh2,
  sha1collisiondetection,
  python3,
  ...
}:
stdenv.mkDerivation {
  pname = "libgit2";
  version = "1.5.0";

  nativeBuildInputs = [
    cmake
    pkg-config
    libssh2
    sha1collisiondetection
    python3
  ];

  src = fetchTarball {
    url = "https://github.com/libgit2/libgit2/archive/refs/tags/v1.5.0.tar.gz";
    sha256 = "sha256-lXFQo+tt56BFoPgdkTfz6WdIngeotTm+8cAGcBP6XqY=";
  };

  cmakeFlags = ["-DCMAKE_BUILD_TYPE=Release"];
}
