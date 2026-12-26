class Apolo < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/Apolo"
  version "1.6.1"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.1/apolo-darwin-arm64.tar.gz"
      sha256 "96b587522d0c5f79561c52d8e41acd189df8e3a3183bd887a26cf4d7d19eb58e"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.1/apolo-darwin-amd64.tar.gz"
      sha256 "752312c0f9e9d8dd7218ce41fe619f5bf9be745a153101cba110e86182f7eb0b"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.1/apolo-linux-arm64.tar.gz"
      sha256 "ddf180c01da518f28976fed5fd7595fadc6d679ea700a887d78fdd75d492a105"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.1/apolo-linux-amd64.tar.gz"
      sha256 "4955306f05395f4ef8f60998cc682a031adf1a768f634dfff69745735b91b64d"
    end
  end

  def install
    libexec.install "apolo"
    # Homebrew does the updates, so Apolo must not replace itself.
    (bin/"apolo").write_env_script libexec/"apolo", APOLO_NO_UPDATE: "1"
  end

  test do
    assert_equal "Apolo v#{version}", shell_output("#{bin}/apolo --version").strip
  end
end
