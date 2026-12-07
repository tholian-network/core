# TODO

## source/protocols/tholian: Ongoing Refactor

- [ ] permissions/Session needs to be implemented, it's the GrantResponse backported
      onto a centralized Session struct that should manage capabilities per_system
      so it needs something like `map[System.Name][]Capability` or similar

- [ ] Make sure that ./source/protocols/tholian/methods/AllMethods.go returns all methods correctly
- [ ] Move ./source/protocols/tholian/methods/Methods.go into GuardMethods.go and WatchtowerMethods.go
- [ ] Verify firewall and scout methods, parameters, and results
- [ ] Continue implementing methods for guard and watchtower

- [ ] Make sure parameters are correctly in-sync with methods
- [ ] Make sure results are correctly in-sync with methods

| Identifier                        | Method | Parameters | Results |
|-----------------------------------|--------|------------|---------|
| guard.Offline                     | [x]    | [x]        |         |
| guard.Online                      | [x]    | [x]        |         |
| watchtower.Connect                | [x]    | [x]        | [x]     |
| watchtower.ConnectSystem          | [x]    | [x]        | [x]     |
| watchtower.Disconnect             | [x]    | [x]        | [x]     |
| watchtower.DisconnectSystem       | [x]    | [x]        | [x]     |
| watchtower.ListSystems            | [x]    | [x]        | [x]     |

