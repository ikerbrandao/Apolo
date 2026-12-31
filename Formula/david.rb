class David < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/David"
  version "1.7.0"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/David/releases/download/v1.7.0/david-darwin-arm64.tar.gz"
      sha256 "1b8201026bc85805f6667923a83b8f9b8938ae5450751806e974270ded3530a8"
    end
    on_intel do
      url "https://github.com/ikerbrandao/David/releases/download/v1.7.0/david-darwin-amd64.tar.gz"
      sha256 "fba34d7d2c7e819f8369ec65f4df81d579964e1637bc215b04793d7f5b297896"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/David/releases/download/v1.7.0/david-linux-arm64.tar.gz"
      sha256 "150aad6a792d206e5e7254a7ce1e0194a1f1c284f12a30d832ed4b2a3ccd15da"
    end
    on_intel do
      url "https://github.com/ikerbrandao/David/releases/download/v1.7.0/david-linux-amd64.tar.gz"
      sha256 "f1d4a9426dd6a90f381c52d1e3a787fcdffc1bdedb22719a807d887be5c42d7d"
    end
  end

  def install
    libexec.install "david"
    # Homebrew does the updates, so David must not replace itself.
    (bin/"david").write_env_script libexec/"david", DAVID_NO_UPDATE: "1"
    # Linux does not know that DAVID and David are the same. The last name is
    # the one it had up to version 1.6.
    letters = "david".chars.map { |c| [c, c.upcase] }
    names = letters[0].product(*letters[1..]).map(&:join)
    (names + ["apolo"]).each do |name|
      bin.install_symlink bin/"david" => name unless (bin/name).exist?
    end
  end

  test do
    %w[david David DAVID dAvId apolo].each do |name|
      assert_equal "David v#{version}", shell_output("#{bin}/#{name} --version").strip
    end
  end
end
