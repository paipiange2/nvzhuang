package tryon

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"os"
	"testing"
)

func TestIsCloudGenerationValidatesClientConfig(t *testing.T) {
	cloud, err := IsCloudGeneration(context.Background(), "", &ModelConfig{
		Provider: "gemini",
		APIKey:   "test-key",
		BaseURL:  "https://generativelanguage.googleapis.com/v1beta",
		Model:    "image-model",
	})
	if err != nil || !cloud {
		t.Fatalf("cloud=%v err=%v", cloud, err)
	}
	if _, err := IsCloudGeneration(context.Background(), "", &ModelConfig{
		Provider: "gemini",
		APIKey:   "test-key",
		BaseURL:  "http://127.0.0.1:8188",
		Model:    "image-model",
	}); err == nil {
		t.Fatal("client-provided loopback endpoint must be rejected before budget deduction")
	}
}

func TestIsCloudGenerationRecognizesConfiguredComfyUI(t *testing.T) {
	cloud, err := IsCloudGeneration(context.Background(), "comfyui", nil)
	if err != nil {
		t.Fatal(err)
	}
	if cloud {
		t.Fatal("configured ComfyUI generation must not consume cloud budget")
	}
}

// Tests use the shipped template even if a developer has private settings.
func TestMain(m *testing.M) {
	adapter, err := gcfg.NewAdapterFile("config.example.yaml")
	if err != nil {
		panic(err)
	}
	if err := adapter.SetPath("../../../manifest/config"); err != nil {
		panic(err)
	}
	g.Cfg().SetAdapter(adapter)
	os.Exit(m.Run())
}
