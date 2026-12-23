class Apolo < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/Apolo"
  version "1.4.5"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.5/apolo-darwin-arm64.tar.gz"
      sha256 "6f21c32a2573c2b10c8581415f32b333dcba3217fb1b152e00f3c72e74955edb"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.5/apolo-darwin-amd64.tar.gz"
      sha256 "4fa062610c75c7b9382d28bfdec2894c6d65f3c22350c29b2207770bc1d3a97e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.5/apolo-linux-arm64.tar.gz"
      sha256 "94bde105dcf06bffc069d59f8e14eecef526808cd3b1bce26e45d9b93e1c64ab"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.5/apolo-linux-amd64.tar.gz"
      sha256 "aa23ac992bd66d516f06ee6f400e1350bf8a5eb71bcf8b8db355edb1a754e06f"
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
