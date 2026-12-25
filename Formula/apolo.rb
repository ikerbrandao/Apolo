class Apolo < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/Apolo"
  version "1.6.0"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.0/apolo-darwin-arm64.tar.gz"
      sha256 "c48dc325e69555021445a013917962aedd258739c57f933e586c3eb605920f23"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.0/apolo-darwin-amd64.tar.gz"
      sha256 "535f73b8cf8c07613d7881aaf4c8290e96d26159c3881c425ce07ab0e9b2c1c2"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.0/apolo-linux-arm64.tar.gz"
      sha256 "a6c6da40ddf92c00a6d99c4fabe5d3d94460acf157089c97fc984c3b44341353"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.0/apolo-linux-amd64.tar.gz"
      sha256 "0f3d71749a123b2e8d843716ebe3ce33c9a10109ac2a82d20b521daa38786460"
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
