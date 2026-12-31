package main

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestGenerateFromDescriptorFixture(t *testing.T) {
	response := generate(validRequest(t))
	require.Empty(t, response.GetError())
	require.Len(t, response.GetFile(), 1)
	content := response.GetFile()[0].GetContent()
	require.Contains(t, content, "pub struct SkuIdentityVersionV1;")
	require.Contains(t, content, "pub struct SkuIdentityVersionV1Input<'a>")
	require.Contains(t, content, "trogon_uuid::uuid5_parts")
	require.Contains(t, content, "pub struct StaticTemplate;")
}

func TestGenerateTreatsEditionFilesLikeProto3(t *testing.T) {
	expected := generate(validRequest(t))
	require.Empty(t, expected.GetError())
	require.NotZero(t, expected.GetSupportedFeatures()&uint64(pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS))

	for _, edition := range []descriptorpb.Edition{
		descriptorpb.Edition_EDITION_2023,
		descriptorpb.Edition_EDITION_2024,
	} {
		t.Run(edition.String(), func(t *testing.T) {
			require.GreaterOrEqual(t, int32(edition), expected.GetMinimumEdition())
			require.LessOrEqual(t, int32(edition), expected.GetMaximumEdition())

			request := validRequest(t)
			for _, file := range request.ProtoFile {
				if file.GetName() == request.FileToGenerate[0] {
					file.Syntax = proto.String("editions")
					file.Edition = edition.Enum()
				}
			}
			response := generate(request)
			require.Empty(t, response.GetError())
			require.Equal(t, expected.GetFile()[0].GetContent(), response.GetFile()[0].GetContent())
		})
	}
}

func validRequest(t *testing.T) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	var descriptors descriptorpb.FileDescriptorSet
	require.NoError(t, proto.Unmarshal(testdataRecipes, &descriptors))
	for _, file := range descriptors.File {
		if file.GetName() != "example/catalog/v1/identity.proto" {
			continue
		}
		filteredEnums := file.EnumType[:0]
		for _, enum := range file.EnumType {
			if enum.GetName() == "MissingNamespaceVersion" {
				continue
			}
			filtered := enum.Value[:0]
			for _, value := range enum.Value {
				if strings.HasPrefix(value.GetName(), "BAD_") || value.GetName() == "EMPTY_NAMESPACE" {
					continue
				}
				filtered = append(filtered, value)
			}
			enum.Value = filtered
			filteredEnums = append(filteredEnums, enum)
		}
		file.EnumType = filteredEnums
	}

	return &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"example/catalog/v1/identity.proto"},
		ProtoFile:      descriptors.File,
		Parameter:      proto.String("language=rust,features=uuid"),
	}
}

func TestGenerateReturnsDescriptorErrors(t *testing.T) {
	response := generate(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"missing.proto"},
		Parameter:      proto.String("language=rust,features=uuid"),
	})
	require.Contains(t, response.GetError(), "find missing.proto")
}

//go:embed testdata/recipes.binpb
var testdataRecipes []byte
