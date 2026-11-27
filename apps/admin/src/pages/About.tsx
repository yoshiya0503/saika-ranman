import SaveIcon from "@mui/icons-material/SaveRounded";
import { useSuspenseQuery } from "@tanstack/react-query";
import Controller from "@/components/Controller";
import Form from "@/components/Form";
import { form } from "@/config";
import Layout from "@/layouts/Layout";
import { type About, aboutQuery, useUpdateAbout } from "@/queries/about";

const AboutForm = () => {
  const { data: about } = useSuspenseQuery(aboutQuery());
  const updateAbout = useUpdateAbout();

  return (
    <>
      <Controller items={[{ id: "about", text: "保存", icon: <SaveIcon /> }]} />
      <Form id="about" items={form.about()} data={about} onSubmit={(data: Partial<About>) => updateAbout.mutate(data)} />
    </>
  );
};

export const AboutPage = () => (
  <Layout title="チーム紹介の編集">
    <AboutForm />
  </Layout>
);

export default AboutPage;
