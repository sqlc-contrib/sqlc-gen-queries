package sqlc_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/sqlc-contrib/sqlc-gen-queries/internal/sqlc"
)

var _ = Describe("Generator edge cases", func() {
	It("returns errors on nil generator, config, or catalog", func() {
		var nilGen *sqlc.Generator
		Expect(nilGen.Generate()).To(MatchError(ContainSubstring("generator is nil")))
		Expect((&sqlc.Generator{}).Generate()).To(MatchError(ContainSubstring("config is nil")))
		Expect((&sqlc.Generator{Config: &sqlc.Config{}}).Generate()).To(MatchError(ContainSubstring("catalog is nil")))
	})

	It("does not mutate PrimaryKey.Name in GetUniqueKeys", func() {
		table := &sqlc.Table{
			Name: "items",
			PrimaryKey: &sqlc.Index{
				Name:  "items_pkey",
				Parts: []sqlc.IndexPart{{Column: "id"}},
			},
		}
		keys := table.GetUniqueKeys()
		Expect(keys).To(HaveLen(1))
		Expect(keys[0].Name).To(Equal("primary key"))
		Expect(table.PrimaryKey.Name).To(Equal("items_pkey"))
		Expect(table.IsPrimaryKey(keys[0])).To(BeTrue())
		Expect(table.IsPrimaryKey(nil)).To(BeFalse())
	})

	It("guards nil receivers and missing columns in catalog helpers", func() {
		var nilCatalog *sqlc.Catalog
		Expect(nilCatalog.GetTable("x")).To(BeNil())

		var nilTable *sqlc.Table
		Expect(nilTable.GetColumn("x")).To(BeNil())
		Expect(nilTable.IsForeignKeyIndex(nil)).To(BeFalse())

		var nilRef *sqlc.ColumnRef
		Expect(nilRef.String()).To(BeEmpty())
		Expect((&sqlc.ColumnRef{Table: &sqlc.Table{Name: "t"}, Name: "missing"}).String()).To(Equal("t.missing"))
	})

	It("disambiguates identically named tables across multiple schemas", func() {
		dir := GinkgoT().TempDir()
		gen := &sqlc.Generator{
			Config: &sqlc.Config{
				Version: "2",
				SQL:     []sqlc.SQL{{Engine: "postgresql", Queries: dir}},
			},
			Catalog: &sqlc.Catalog{
				Schemas: []sqlc.Schema{
					{
						Name: "alpha",
						Tables: []sqlc.Table{{
							Name:       "users",
							Columns:    []sqlc.Column{{Name: "id", Type: "int"}},
							PrimaryKey: &sqlc.Index{Parts: []sqlc.IndexPart{{Column: "id"}}},
						}},
					},
					{
						Name: "beta",
						Tables: []sqlc.Table{{
							Name:       "users",
							Columns:    []sqlc.Column{{Name: "id", Type: "int"}},
							PrimaryKey: &sqlc.Index{Parts: []sqlc.IndexPart{{Column: "id"}}},
						}},
					},
				},
			},
		}
		Expect(gen.Generate()).To(Succeed())
		Expect(filepath.Join(dir, "alpha_users.sql")).To(BeAnExistingFile())
		Expect(filepath.Join(dir, "beta_users.sql")).To(BeAnExistingFile())
	})

	It("skips Update* for all-PK join tables and Insert* for all-generated tables", func() {
		dir := GinkgoT().TempDir()
		gen := &sqlc.Generator{
			Config: &sqlc.Config{
				Version: "2",
				SQL:     []sqlc.SQL{{Engine: "postgresql", Queries: dir}},
			},
			Catalog: &sqlc.Catalog{
				Schemas: []sqlc.Schema{{
					Name: "public",
					Tables: []sqlc.Table{
						{
							Name: "user_roles",
							Columns: []sqlc.Column{
								{Name: "user_id", Type: "int"},
								{Name: "role_id", Type: "int"},
							},
							PrimaryKey: &sqlc.Index{Parts: []sqlc.IndexPart{{Column: "user_id"}, {Column: "role_id"}}},
						},
						{
							Name: "computed_only",
							Columns: []sqlc.Column{
								{Name: "val", Type: "text", Attributes: sqlc.Attributes{Comment: sqlc.GeneratedMarker}},
							},
						},
					},
				}},
			},
		}
		Expect(gen.Generate()).To(Succeed())

		joinSQL, err := os.ReadFile(filepath.Join(dir, "user_roles.sql"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(joinSQL)).NotTo(ContainSubstring("UPDATE user_roles"))
		Expect(string(joinSQL)).To(ContainSubstring("INSERT INTO user_roles"))
		Expect(string(joinSQL)).To(ContainSubstring("pgxquery"))

		compSQL, err := os.ReadFile(filepath.Join(dir, "computed_only.sql"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(compSQL)).NotTo(ContainSubstring("INSERT INTO computed_only"))
	})

	It("returns an error instead of panicking when a foreign key references an unknown table", func() {
		dir := GinkgoT().TempDir()
		gen := &sqlc.Generator{
			Config: &sqlc.Config{
				Version: "2",
				SQL: []sqlc.SQL{{
					Engine:  "postgresql",
					Queries: dir,
					Codegen: []sqlc.Codegen{{
						Plugin: sqlc.PluginName,
						Options: sqlc.CodegenOptions{
							Queries: sqlc.QueryOptions{Include: []string{"GetPostWithGhost"}},
						},
					}},
				}},
			},
			Catalog: &sqlc.Catalog{
				Schemas: []sqlc.Schema{{
					Name: "public",
					Tables: []sqlc.Table{{
						Name:       "posts",
						Columns:    []sqlc.Column{{Name: "id", Type: "int"}, {Name: "ghost_id", Type: "int"}},
						PrimaryKey: &sqlc.Index{Parts: []sqlc.IndexPart{{Column: "id"}}},
						ForeignKeys: []sqlc.ForeignKey{{
							Name:    "fk_ghost",
							Columns: []string{"ghost_id"},
							References: struct {
								Table   string   `json:"table"`
								Columns []string `json:"columns,omitempty"`
							}{Table: "ghosts", Columns: []string{"id"}},
						}},
					}},
				}},
			},
		}
		Expect(gen.Generate()).To(MatchError(ContainSubstring("unknown table")))
	})
})
